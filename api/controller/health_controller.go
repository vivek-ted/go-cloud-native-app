// Package controller translates HTTP requests into usecase calls and usecase
// results into HTTP responses. Controllers hold no business rules.
package controller

import (
	"net/http"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
	"github.com/vivek-ted/go-cloud-native-app/util/httputil"
)

const statusOK = "ok"

// HealthController reports that the process is alive and able to serve HTTP.
// It deliberately checks no dependencies: a database outage must not make
// Kubernetes restart every pod (that is what a separate readiness check is for).
type HealthController struct{}

// Health handles GET /healthz.
func (hc *HealthController) Health(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, domain.HealthResponse{Status: statusOK})
}
