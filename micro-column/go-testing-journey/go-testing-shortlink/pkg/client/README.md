# Pact Contract Testing Guide

Rules for writing maintainable Pact contract tests for `UserServiceClient`, from the consumer test to the provider verification.

## Contents

- [Overview](#overview)
- [Layout](#layout)
- [Quick Start](#quick-start)
- [Rules for Consumer Tests](#rules-for-consumer-tests)
- [Rules for Provider Verification](#rules-for-provider-verification)
- [Adding a New API Call](#adding-a-new-api-call)
- [Makefile Targets and Configuration](#makefile-targets-and-configuration)
- [Troubleshooting](#troubleshooting)

## Overview

A contract test checks that a consumer and a provider agree on how they talk to each other, without starting both at the same time.

| Side     | Service                                    | Responsibility                                          |
|----------|--------------------------------------------|---------------------------------------------------------|
| Consumer | `ShortlinkService` (`UserServiceClient`)   | Records the requests it sends and the responses it needs |
| Provider | `UserService` (dummy service in `test/e2e`) | Proves it can answer every recorded request             |

The flow has two steps, and the pact file connects them:

```mermaid
flowchart LR
    A[Consumer test<br/>pkg/client] -->|writes| B[(pacts/ShortlinkService-UserService.json)]
    B -->|read by| C[Provider verification<br/>test/e2e/user-service]
```

A Pact test is a unit test of the API client. It does not test business logic, and it is not the docker-compose E2E test in `test/e2e`.

## Layout

| Path                                                                                      | Purpose                                              |
|-------------------------------------------------------------------------------------------|------------------------------------------------------|
| [user_service_client.go](./user_service_client.go)                                        | The client under test                                |
| [user_service_client_contract_test.go](./user_service_client_contract_test.go)            | Consumer contract test (build tag `contract`)        |
| `pacts/`                                                                                  | Generated pact file; committed to git                |
| [provider_test.go](../../test/e2e/user-service/provider_test.go)                          | Provider verification with state handlers            |
| [main.go](../../test/e2e/user-service/main.go)                                            | Dummy provider with a mutable user table             |

## Quick Start

Install the native Pact library once. A normal user has no write access to `/usr/local/lib`, so install it into your home directory:

```bash
mkdir -p ~/.pact/lib && pact-go install -d ~/.pact/lib
```

Run the consumer test, then verify the provider against the generated pact. Run them in this order:

```bash
make test-contract   # generates pkg/client/pacts/*.json
make test-provider   # verifies the provider against that file
```

Both targets are quiet by default. For verbose Pact logs, run `make test-provider PACT_LOG_LEVEL=INFO`.

## Rules for Consumer Tests

### 1. Describe interactions as data

Each interaction is one entry in the `userServiceCases` table. The table describes the interaction, and one loop runs every entry. Do not copy and paste an `AddInteraction()` chain per API call.

```go
{
    name:    "CanCreateLink/allowed",
    state:   stateUserCanCreate,
    desc:    "a request to check user 123's permission",
    method:  http.MethodGet,
    path:    "/users/123/permissions",
    status:  http.StatusOK,
    respond: permissionBody(true),
    call: func(t *testing.T, c *client.UserServiceClient) {
        canCreate, err := c.CanCreateLink(context.Background(), "123")
        assert.NoError(t, err)
        assert.True(t, canCreate)
    },
},
```

### 2. Use one Pact instance per consumer and provider pair

Create the pact once in the top-level test, and call `AddInteraction().ExecuteTest(...)` for every case. All interactions then land in one pact file.

### 3. Run subtests serially

Never call `t.Parallel()` in these subtests. The Pact mock provider is not thread-safe, and parallel runs fail with errors such as `unable to start the mock server` and data races.

### 4. Put provider state names in constants

State names are strings that must match on both sides. Define them once per module as constants. The provider lives in a separate Go module, so it declares the same constants. Keep both lists identical, and comment both places.

### 5. Match by shape, not by exact value

Use matchers (`matchers.Like`, `matchers.Regex`, `matchers.EachLike`) so the contract does not break when example data changes. Keep a reusable builder such as `permissionBody(canCreate)` for repeated response shapes.

```go
func permissionBody(canCreate bool) consumer.V4ResponseBuilderFunc {
    return func(b *consumer.V4ResponseBuilder) {
        b.Header("Content-Type", matchers.String("application/json"))
        b.JSONBody(matchers.MapMatcher{"can_create": matchers.Like(canCreate)})
    }
}
```

When the response is a real struct, `BodyMatch(&Struct{})` with `pact:"..."` tags generates the rules from the struct.

### 6. Cover error responses, not only the happy path

Every API call needs the failure cases the client handles, such as 404 and 5xx. The table already has an "unknown user" case with status 404. For responses without a body, leave `respond` as `nil`. The test code skips the builder, because passing a nil builder to `WillRespondWith` panics.

### 7. Keep assertions about the client only

In the `call` function, assert what the client returns: the parsed value or the error. Do not assert on mock server details or business rules.

### 8. Keep each interaction independent

An interaction must not rely on another interaction having run first. The provider verifies each one in isolation.

## Rules for Provider Verification

### 1. Register a state handler for every state

`StateHandlers` is a map from state name to a function that prepares the provider. Without a handler, Pact only logs a warning and the interaction can pass without the state ever being set up.

```go
StateHandlers: models.StateHandlers{
    stateUserCanCreate:    userState("123", true),
    stateUserCannotCreate: userState("456", false),
    stateUserNotFound:     func(bool, models.ProviderState) (models.ProviderStateResponse, error) {
        deleteUser("999")
        return nil, nil
    },
},
```

### 2. Set up on `setup=true`, clean up on teardown

The handler is called twice per interaction. Create data when `setup` is true, and remove it when `setup` is false, so one interaction cannot leak data into the next.

### 3. Do not weaken the contract in the provider

Do not use request filters or hard-coded responses to make verification pass. Fix the provider or renegotiate the contract.

### 4. Keep the dummy provider aligned with the E2E tests

The dummy service in `test/e2e/user-service` is shared with the docker-compose E2E test, which uses the `user-with-permission` user. Changes for Pact must keep that user working.

## Adding a New API Call

1. Add a method to the client, for example `GetUser`.
2. Add provider state constants for the new states, in both the consumer test and `provider_test.go`.
3. Add one or more `contractCase` entries: the success case plus each error case the client handles.
4. Add matching `StateHandlers` in `provider_test.go`, and extend the dummy provider if it cannot produce the response.
5. Run `make test-contract`, then `make test-provider`.
6. Commit the regenerated pact file together with the code.

When a table grows large, split it by resource into separate test files. Keep a single shared pact instance, for example in a package-level helper, so everything still ends up in one pact file.

Keep unusual interactions, such as TLS, plugins, or messages, as separate standalone tests.

## Makefile Targets and Configuration

| Target               | What it does                                                                 |
|----------------------|------------------------------------------------------------------------------|
| `make test-contract` | Deletes `pkg/client/pacts`, runs the consumer test, regenerates the pact file |
| `make test-provider` | Verifies the dummy provider against the pact file                            |

| Variable         | Default           | Purpose                                                      |
|------------------|-------------------|--------------------------------------------------------------|
| `PACT_LIB_DIR`   | `~/.pact/lib`     | Directory containing `libpact_ffi`                           |
| `PACT_LOG_LEVEL` | `ERROR`           | Pact log level: `TRACE`, `DEBUG`, `INFO`, `WARN`, `ERROR`    |

`PACT_DO_NOT_TRACK=true` is always set by the Makefile, to turn off the anonymous usage statistics notice.

## Troubleshooting

| Symptom                                                  | Cause and fix                                                                                                  |
|----------------------------------------------------------|----------------------------------------------------------------------------------------------------------------|
| `ld: library 'pact_ffi' not found`                       | The native library is missing. Run `pact-go install -d ~/.pact/lib` and use the Makefile, or set `CGO_LDFLAGS="-L$HOME/.pact/lib"` |
| Old interactions remain in the pact file                 | Pact merges into an existing file. Delete `pkg/client/pacts` (`make test-contract` does this)                  |
| Provider verification passes but the state was not used  | A state handler is missing. Check that the state name is identical on both sides                              |
| `[ERROR] failed to log to stdout: can't set logger`      | Known pact-go behavior: it re-initializes its logger for each interaction. It does not affect the result      |
| Subtests fail with `unable to start the mock server`     | A subtest calls `t.Parallel()`. Remove it                                                                      |
| `cannot use tc.method (string) as consumer.Method`       | Declare the field as `consumer.Method`, or convert with `consumer.Method(...)`                                 |
| Test result shows `(cached)`                             | Run with `-count=1`. The Makefile targets already do                                                           |
