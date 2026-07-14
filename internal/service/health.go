package service

// HealthInfo represents the health check response data
type HealthInfo struct {
	Message     string `json:"message"`
	ServiceName string `json:"service_name"`
	InstanceID  string `json:"instance_id"`
}

// Health interface for health check service
//
//go:generate mockery --name=Health --filename=health.go --outpkg=mocks_health
type Health interface {
	GetHealthInfo() HealthInfo
}

type health struct {
	serviceName string
	instanceID  string
}

// NewHealth creates a new Health service instance
func NewHealth(serviceName, instanceID string) Health {
	return &health{
		serviceName: serviceName,
		instanceID:  instanceID,
	}
}

func (h *health) GetHealthInfo() HealthInfo {
	return HealthInfo{
		Message:     "ok",
		ServiceName: h.serviceName,
		InstanceID:  h.instanceID,
	}
}
