package endpoint

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ManTT-Data/golang-course/internal/api"
)

func TestHealthCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		config *api.Config

		expectedStatusCode      int
		expectedMessage         string
		expectedServiceName     string
		expectedInstanceID      string
	}{
		{
			name: "Health check returns ok with configured instance ID",

			config: &api.Config{
				AppName:    "test_service",
				AppPort:    "8080",
				InstanceID: "test-instance-123",
			},

			expectedStatusCode:  http.StatusOK,
			expectedMessage:     "ok",
			expectedServiceName: "test_service",
			expectedInstanceID:  "test-instance-123",
		},
		{
			name: "Health check generates UUID when instance ID is empty",

			config: &api.Config{
				AppName:    "another_service",
				AppPort:    "8081",
				InstanceID: "",
			},

			expectedStatusCode:  http.StatusOK,
			expectedMessage:     "ok",
			expectedServiceName: "another_service",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			apiEngine := api.NewEngine(tc.config)

			req := httptest.NewRequest("GET", "/health-check", nil)
			respRec := httptest.NewRecorder()
			apiEngine.ServeHTTP(respRec, req)

			assert.Equal(t, tc.expectedStatusCode, respRec.Code)

			var body map[string]interface{}
			err := json.Unmarshal(respRec.Body.Bytes(), &body)
			require.NoError(t, err)

			assert.Equal(t, tc.expectedMessage, body["message"])
			assert.Equal(t, tc.expectedServiceName, body["service_name"])

			if tc.expectedInstanceID != "" {
				assert.Equal(t, tc.expectedInstanceID, body["instance_id"])
			} else {
				// When instance ID is empty, a UUID should be auto-generated
				instanceID, ok := body["instance_id"].(string)
				assert.True(t, ok)
				assert.NotEmpty(t, instanceID)
				// Verify it looks like a UUID (36 chars with hyphens)
				assert.Len(t, instanceID, 36)
			}
		})
	}
}

func TestHealthCheck_WrongEndpoint(t *testing.T) {
	t.Parallel()

	cfg := &api.Config{
		AppName: "test_service",
		AppPort: "8080",
	}

	apiEngine := api.NewEngine(cfg)

	req := httptest.NewRequest("GET", "/health-check2", nil)
	respRec := httptest.NewRecorder()
	apiEngine.ServeHTTP(respRec, req)

	assert.Equal(t, http.StatusNotFound, respRec.Code)
}
