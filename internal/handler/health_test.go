package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	mocks_health "github.com/ManTT-Data/golang-course/internal/service/mocks_health"
	"github.com/ManTT-Data/golang-course/internal/service"
)

func TestHealth_HealthCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		setupMockSvc     func() *mocks_health.Health
		setupTestRequest func(c *gin.Context)

		expectedStatusCode int
		expectedResponse   string
	}{
		{
			name: "normal case",

			setupMockSvc: func() *mocks_health.Health {
				mockSvc := mocks_health.NewHealth(t)
				mockSvc.On("GetHealthInfo").Return(service.HealthInfo{
					Message:     "ok",
					ServiceName: "test_service",
					InstanceID:  "test-instance-123",
				})
				return mockSvc
			},
			setupTestRequest: func(c *gin.Context) {
				c.Request = httptest.NewRequest(http.MethodGet, "/health-check", nil)
			},

			expectedStatusCode: http.StatusOK,
			expectedResponse:   `{"message":"ok","service_name":"test_service","instance_id":"test-instance-123"}`,
		},
		{
			name: "normal case - empty instance ID",

			setupMockSvc: func() *mocks_health.Health {
				mockSvc := mocks_health.NewHealth(t)
				mockSvc.On("GetHealthInfo").Return(service.HealthInfo{
					Message:     "ok",
					ServiceName: "another_service",
					InstanceID:  "",
				})
				return mockSvc
			},
			setupTestRequest: func(c *gin.Context) {
				c.Request = httptest.NewRequest(http.MethodGet, "/health-check", nil)
			},

			expectedStatusCode: http.StatusOK,
			expectedResponse:   `{"message":"ok","service_name":"another_service","instance_id":""}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)

			tc.setupTestRequest(c)

			mockSvc := tc.setupMockSvc()
			healthHandler := NewHealth(mockSvc)
			healthHandler.HealthCheck(c)

			assert.Equal(t, tc.expectedStatusCode, rec.Code)
			assert.Equal(t, tc.expectedResponse, rec.Body.String())
		})
	}
}
