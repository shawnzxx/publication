// user-service/provider_test.go

package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
)

// These names must match the provider states in
// pkg/client/user_service_client_contract_test.go (a different Go module, so they cannot be shared).
const (
	stateUserCanCreate    = "user 123 exists and has creation permission"
	stateUserCannotCreate = "user 456 exists and has no creation permission"
	stateUserNotFound     = "user 999 does not exist"
)

// userState returns a handler that creates the user on setup and removes it on teardown.
func userState(id string, canCreate bool) models.StateHandler {
	return func(setup bool, _ models.ProviderState) (models.ProviderStateResponse, error) {
		if setup {
			setUser(id, canCreate)
		} else {
			deleteUser(id)
		}
		return nil, nil
	}
}

func TestProvider_Verification(t *testing.T) {
	go main()
	time.Sleep(1 * time.Second)

	verifier := provider.NewVerifier()

	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: "http://localhost:8090",
		PactFiles:       []string{filepath.ToSlash("../../../pkg/client/pacts/ShortlinkService-UserService.json")},
		ProviderVersion: "1.0.0",
		StateHandlers: models.StateHandlers{
			stateUserCanCreate:    userState("123", true),
			stateUserCannotCreate: userState("456", false),
			// Nothing to create: user 999 must simply not exist, which is the default.
			stateUserNotFound: func(bool, models.ProviderState) (models.ProviderStateResponse, error) {
				deleteUser("999")
				return nil, nil
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}
