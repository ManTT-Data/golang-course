package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealth_GetHealthInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string

		serviceName string
		instanceID  string

		expectedMessage string
	}{
		{
			name: "normal case - with instance ID",

			serviceName:     "test_service",
			instanceID:      "test-instance-123",

			expectedMessage: "ok",
		},
		{
			name: "normal case - empty instance ID",

			serviceName:     "another_service",
			instanceID:      "",

			expectedMessage: "ok",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := NewHealth(tc.serviceName, tc.instanceID)
			info := svc.GetHealthInfo()

			assert.Equal(t, tc.expectedMessage, info.Message)
			assert.Equal(t, tc.serviceName, info.ServiceName)
			assert.Equal(t, tc.instanceID, info.InstanceID)
		})
	}
}
