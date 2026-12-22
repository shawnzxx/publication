//go:build contract

package client_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/bigwhite/shortlink/pkg/client"
	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/pact-foundation/pact-go/v2/matchers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Provider state names. The provider verification (test/e2e/user-service/provider_test.go)
// lives in a separate Go module, so it must register StateHandlers with exactly the same strings.
const (
	stateUserCanCreate    = "user 123 exists and has creation permission"
	stateUserCannotCreate = "user 456 exists and has no creation permission"
	stateUserNotFound     = "user 999 does not exist"
)

// permissionBody builds a 200 JSON response builder for the permissions endpoint.
func permissionBody(canCreate bool) consumer.V4ResponseBuilderFunc {
	return func(b *consumer.V4ResponseBuilder) {
		b.Header("Content-Type", matchers.String("application/json"))
		b.JSONBody(matchers.MapMatcher{
			"can_create": matchers.Like(canCreate),
		})
	}
}

// contractCase describes one interaction and how the client is exercised against it.
// Adding a new API call to the contract means adding one entry to the table.
type contractCase struct {
	name    string
	state   string
	desc    string
	method  consumer.Method
	path    string
	status  int
	respond consumer.V4ResponseBuilderFunc // nil means the response has no headers or body
	call    func(t *testing.T, c *client.UserServiceClient)
}

var userServiceCases = []contractCase{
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
	{
		name:    "CanCreateLink/not allowed",
		state:   stateUserCannotCreate,
		desc:    "a request to check user 456's permission",
		method:  http.MethodGet,
		path:    "/users/456/permissions",
		status:  http.StatusOK,
		respond: permissionBody(false),
		call: func(t *testing.T, c *client.UserServiceClient) {
			canCreate, err := c.CanCreateLink(context.Background(), "456")
			assert.NoError(t, err)
			assert.False(t, canCreate)
		},
	},
	{
		name:   "CanCreateLink/user not found",
		state:  stateUserNotFound,
		desc:   "a request to check unknown user 999's permission",
		method: http.MethodGet,
		path:   "/users/999/permissions",
		status: http.StatusNotFound,
		call: func(t *testing.T, c *client.UserServiceClient) {
			canCreate, err := c.CanCreateLink(context.Background(), "999")
			assert.Error(t, err)
			assert.False(t, canCreate)
		},
	},
}

func TestUserServiceClient_Contract(t *testing.T) {
	// One Pact instance for the whole test so every interaction ends up in the same pact file.
	pact, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
		Consumer: "ShortlinkService",
		Provider: "UserService",
		Host:     "127.0.0.1",
	})
	require.NoError(t, err)

	// Do not call t.Parallel() here: the Pact mock provider is not thread-safe.
	for _, tc := range userServiceCases {
		t.Run(tc.name, func(t *testing.T) {
			var builders []consumer.V4ResponseBuilderFunc
			if tc.respond != nil {
				builders = append(builders, tc.respond)
			}

			err := pact.
				AddInteraction().
				Given(tc.state).
				UponReceiving(tc.desc).
				WithRequest(tc.method, tc.path).
				WillRespondWith(tc.status, builders...).
				ExecuteTest(t, func(config consumer.MockServerConfig) error {
					tc.call(t, &client.UserServiceClient{
						BaseURL:    fmt.Sprintf("http://%s:%d", config.Host, config.Port),
						HTTPClient: &http.Client{},
					})
					return nil
				})
			require.NoError(t, err)
		})
	}
}
