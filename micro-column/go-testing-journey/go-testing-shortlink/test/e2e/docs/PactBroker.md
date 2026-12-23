# Self-hosted Pact Broker + Jenkins Pipeline: Blocking PR Merge on Contract Breaks

## Executive Summary

Yes, you can self-host a Pact Broker. The open-source image `pactfoundation/pact-broker` runs as a normal container and only needs a PostgreSQL database[^1][^2]. Your project already uses pact-go v2.4.2, with the consumer test writing a local pact file and the provider test verifying that local file[^3][^4]. To block merges you need four things:

1. A Broker (container, Postgres, ingress, auth).
2. Jenkins publishing pacts and running `can-i-deploy`/`can-i-merge`.
3. A provider verification job that publishes results back to the Broker.
4. GitHub branch protection that requires the Jenkins status check[^5][^6].

## High-level Steps

### Step 1 – Deploy the Pact Broker in your cluster
- Image: `pactfoundation/pact-broker`. Pin a version tag (for example `3.3.1-pactbroker2.125.0`) rather than `latest`[^2].
- Use PostgreSQL as the database. SQLite is only for experiments[^2].
- Resources: a Deployment, a Service on port 9292, an HTTPS Ingress, and credentials from Secrets[^2].
- Minimum env vars[^2]:
  - `PACT_BROKER_DATABASE_URL` (or the individual `PACT_BROKER_DATABASE_*` variables)
  - `PACT_BROKER_BASIC_AUTH_USERNAME` / `PACT_BROKER_BASIC_AUTH_PASSWORD`
  - `PACT_BROKER_BASE_URL` (the external URL)
  - `PACT_BROKER_PUBLIC_HEARTBEAT=true` for health probes
  - `PACT_BROKER_WEBHOOK_HOST_WHITELIST` to restrict webhook targets
- Health endpoint: `/diagnostic/status/heartbeat`. It does not check the database[^2].
- Helm: a community-maintained chart exists (`pact-foundation/pact-broker-chart`), not officially supported. Chart v4+ needs an external PostgreSQL[^2]. A plain Deployment/Service manifest is an equally valid option.
- Production: persistent and backed-up Postgres, TLS at the ingress, and cleanup run externally if you run multiple replicas[^2].
- PactFlow is the managed commercial alternative. You do not need it for a self-hosted setup[^2].

### Step 2 – Verify connectivity (Jenkins ↔ Broker)
- Jenkins to Broker: DNS, routing, firewall, and TLS trust must work from the actual Docker runtime or agent. Kubernetes service DNS only works for in-cluster workloads. External agents need a private ingress or DNS[^6].
- Broker to Jenkins: the Broker needs egress to Jenkins for webhooks. If it cannot reach Jenkins, trigger provider verification from consumer CI instead[^6].

### Step 3 – Consumer pipeline (Jenkins): publish and gate
- Install the Pact CLI, or use the `pactfoundation/pact-cli` Docker image[^6]. Store Broker credentials in Jenkins credentials and expose them as `PACT_BROKER_USERNAME` / `PACT_BROKER_PASSWORD`[^6].
- Run `make test-contract` first, then publish the generated pacts. Use the commit SHA as the version and the branch name[^4][^7]:

```sh
pact-broker publish pkg/client/pacts \
  --consumer-app-version "$GIT_SHA" --branch "$GIT_BRANCH"
```

- Gate the PR (exit code 0 means pass, 1 means fail)[^8]:

```sh
pact-broker can-i-deploy \
  --pacticipant ShortlinkService --version "$GIT_SHA" \
  --pacticipant UserService --branch main \
  --retry-while-unknown 30 --retry-interval 10
```

- Do not use `--dry-run` in an enforced gate[^8].
- Register each pacticipant's main branch in the Broker[^8].

### Step 4 – Provider pipeline: verify pacts and publish results
- Change `test/e2e/user-service/provider_test.go` to verify from the Broker instead of the local file. Keep the server startup and `StateHandlers`[^3][^7]:

```go
err := verifier.VerifyProvider(t, provider.VerifyRequest{
    ProviderBaseURL: "http://localhost:8090",
    Provider:        "UserService",
    ProviderVersion: os.Getenv("GIT_SHA"),
    ProviderBranch:  os.Getenv("GIT_BRANCH"),
    BrokerURL:       os.Getenv("PACT_BROKER_BASE_URL"),
    BrokerUsername:  os.Getenv("PACT_BROKER_USERNAME"),
    BrokerPassword:  os.Getenv("PACT_BROKER_PASSWORD"),
    ConsumerVersionSelectors: []provider.Selector{
        &provider.ConsumerVersionSelector{MainBranch: true},
        &provider.ConsumerVersionSelector{DeployedOrReleased: true},
        &provider.ConsumerVersionSelector{MatchingBranch: true},
    },
    EnablePending:              true,
    PublishVerificationResults: true,
    StateHandlers:              existingStateHandlers,
})
```

- Set `BrokerURL` explicitly in pact-go v2.4.2[^7].
- Provider PRs that break a previously supported pact fail verification, so the provider repo's PR is blocked[^8].

### Step 5 – Trigger provider verification on consumer changes (webhook)
- Create a Broker webhook on the `contract_requiring_verification_published` event (Broker 2.82.0+) that calls Jenkins, either via the Generic Webhook Trigger plugin or `buildWithParameters`[^6].
- The provider job must check out the provider SHA and branch given by the webhook. It must verify that exact pact URL and publish the result[^6].
- Restrict the Jenkins token and use a scoped service account[^6].
- Pending handling does not apply to this webhook-triggered verification. A failure there blocks the consumer gate[^8].

### Step 6 – Block merges in GitHub
- Use a Jenkins Multibranch Pipeline with GitHub Branch Source. The GitHub App needs Commit statuses read/write[^6].
- In branch protection, require the Jenkins status check. A failed or pending required status blocks the merge[^5][^6].
- A provider-repo status alone does not gate a consumer PR. The consumer Jenkins job waits for the Broker result and reports its own status[^6].
- Check that the SHA Jenkins publishes matches the PR head SHA that GitHub requires[^6].
- Do not expose Broker credentials to untrusted fork PRs[^6].

### Step 7 – Deployment gate (optional)
- Before deploy: `can-i-deploy --to-environment <env>`. After deploy: `record-deployment`[^8].

## Local Project Notes
- The project uses pact-go v2.4.2 and a V4 pact between `ShortlinkService` and `UserService`[^3].
- The Makefile has `test-contract` and `test-provider` targets[^4].
- No Broker or CI config exists today[^3].
- `pact-go install` installs only the FFI library, so install the Broker CLI separately[^7].
- v2.4.2 hardcodes `-L/tmp` in its cgo flags. Newer Go versions on Linux may reject this, so check issue #678 before upgrading Go[^7].

```mermaid
flowchart LR
  C[Consumer PR in Jenkins] -->|publish pact + SHA + branch| B[(Pact Broker in cluster + Postgres)]
  B -->|webhook| P[Provider verification job in Jenkins]
  P -->|publish verification result| B
  C -->|can-i-deploy / can-i-merge| B
  C -->|commit status| G[GitHub branch protection]
```

## Confidence Assessment
- High confidence: the Broker is self-hostable, needs Postgres, and the CLI/webhook/can-i-deploy workflow, all from official docs.
- Medium: the Jenkins snippets and webhook JSON are examples and were not tested against your Jenkins or Broker. Exact Jenkins status context names depend on configuration.
- The local project has no CI config, so pipeline specifics are assumptions.
- `can-i-merge` appeared in a Jenkins example only. The CLI documentation checked covers `can-i-deploy`, so verify `can-i-merge` against your CLI version before use.
- The Helm chart is community-maintained.

## Footnotes
[^1]: https://docs.pact.io/pact_broker
[^2]: https://github.com/pact-foundation/pact-broker-docker/blob/main/README.md ; https://docs.pact.io/pact_broker/configuration/settings ; https://hub.docker.com/r/pactfoundation/pact-broker
[^3]: micro-column/go-testing-journey/go-testing-shortlink/go.mod:3-8 ; pkg/client/user_service_client_contract_test.go:18-123 ; test/e2e/user-service/provider_test.go:16-53
[^4]: micro-column/go-testing-journey/go-testing-shortlink/Makefile:22-46
[^5]: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches#require-status-checks-before-merging
[^6]: https://docs.pact.io/pact_broker/webhooks ; https://docs.pact.io/pact_broker/webhooks/template_library ; https://www.jenkins.io/doc/book/pipeline/multibranch/ ; https://plugins.jenkins.io/generic-webhook-trigger/
[^7]: https://github.com/pact-foundation/pact-go/blob/v2.4.2/provider/verify_request.go#L212-L266 ; https://docs.pact.io/pact_broker/publishing_and_retrieving_pacts ; https://github.com/pact-foundation/pact-go/issues/678
[^8]: https://docs.pact.io/pact_broker/client_cli/readme#can-i-deploy ; https://docs.pact.io/pact_nirvana/step_6 ; https://docs.pact.io/pact_broker/advanced_topics/pending_pacts ; https://docs.pact.io/pact_broker/recording_deployments_and_releases
