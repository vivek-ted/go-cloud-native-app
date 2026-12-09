package route

import (
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/api/controller"
	"github.com/vivek-ted/go-cloud-native-app/bootstrap"
)

// NewHealthRouter registers GET /healthz (the Kubernetes liveness/readiness probe and ALB health check).
func NewHealthRouter(_ *bootstrap.Application, mux *http.ServeMux) {
	hc := &controller.HealthController{}
	mux.HandleFunc("GET /healthz", hc.Health)
}
