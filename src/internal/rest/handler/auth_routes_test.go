package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/middleware"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"github.com/go-chi/chi/v5"
)

const testAuthUuid = "11111111-1111-1111-1111-111111111111"

func newTestAuthorizer() *middleware.Authorizer {
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return middleware.NewAuthorizer(true, nil, mon)
}

func newTestMonitor() *monitor.Monitor {
	return monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
}

func assertRouteRequiresAuth(t *testing.T, mux *chi.Mux, method string, path string) {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("%s %s: expected 401 without credentials, got %d", method, path, w.Code)
	}
}

func TestNewUserDeleteRouteIsAuthenticated(t *testing.T) {
	mux := chi.NewRouter()
	h := NewUserHandler(newTestMonitor(), nil)
	h.RegisterRoutes(mux, ApiVersionV1, newTestAuthorizer())

	assertRouteRequiresAuth(t, mux, http.MethodDelete, "/v1/user/"+testAuthUuid)
}

func TestNewGroupDeleteRouteIsAuthenticated(t *testing.T) {
	mux := chi.NewRouter()
	h := NewGroupHandler(newTestMonitor(), nil)
	h.RegisterRoutes(mux, ApiVersionV1, newTestAuthorizer())

	assertRouteRequiresAuth(t, mux, http.MethodDelete, "/v1/group/"+testAuthUuid)
}

func TestNewSnapshotDeleteAndSkillRoutesAreAuthenticated(t *testing.T) {
	mux := chi.NewRouter()
	h := NewSnapshotHandler(newTestMonitor(), nil, nil)
	h.RegisterRoutes(mux, ApiVersionV1, newTestAuthorizer())

	assertRouteRequiresAuth(t, mux, http.MethodDelete, "/v1/snapshot/"+testAuthUuid)
	assertRouteRequiresAuth(t, mux, http.MethodPatch, "/v1/snapshot/"+testAuthUuid+"/skill/ATTACK")
}

func TestNewGroupSnapshotDeleteAndSkillRoutesAreAuthenticated(t *testing.T) {
	mux := chi.NewRouter()
	h := NewGroupSnapshotHandler(newTestMonitor(), nil, nil)
	h.RegisterRoutes(mux, ApiVersionV1, newTestAuthorizer())

	assertRouteRequiresAuth(t, mux, http.MethodDelete, "/v1/group/"+testAuthUuid+"/snapshot/"+testAuthUuid)
	assertRouteRequiresAuth(t, mux, http.MethodPatch, "/v1/group/"+testAuthUuid+"/snapshot/"+testAuthUuid+"/skill/ATTACK")
}
