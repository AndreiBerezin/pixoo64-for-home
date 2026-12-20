package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type doorbellCall struct {
	on     bool
	camera string
}

type fakeHandler struct {
	doorbellCalls []doorbellCall
}

func (h *fakeHandler) SetOnAir(on bool) {}

func (h *fakeHandler) SetDoorbell(on bool, camera string) {
	h.doorbellCalls = append(h.doorbellCalls, doorbellCall{on: on, camera: camera})
}

func serve(routes http.Handler, method string, target string) int {
	recorder := httptest.NewRecorder()
	routes.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
	return recorder.Code
}

func TestServer_Doorbell(t *testing.T) {
	t.Run("on with camera", func(t *testing.T) {
		handler := &fakeHandler{}
		routes := New("", handler).routes()
		assert.Equal(t, http.StatusOK, serve(routes, http.MethodPost, "/doorbell/on?camera=camera.door"))
		assert.Equal(t, []doorbellCall{{on: true, camera: "camera.door"}}, handler.doorbellCalls)
	})

	t.Run("on without camera", func(t *testing.T) {
		handler := &fakeHandler{}
		routes := New("", handler).routes()
		assert.Equal(t, http.StatusBadRequest, serve(routes, http.MethodPost, "/doorbell/on"))
		assert.Empty(t, handler.doorbellCalls)
	})

	t.Run("off", func(t *testing.T) {
		handler := &fakeHandler{}
		routes := New("", handler).routes()
		assert.Equal(t, http.StatusOK, serve(routes, http.MethodPost, "/doorbell/off"))
		assert.Equal(t, []doorbellCall{{on: false, camera: ""}}, handler.doorbellCalls)
	})

	t.Run("get is not allowed", func(t *testing.T) {
		handler := &fakeHandler{}
		routes := New("", handler).routes()
		assert.Equal(t, http.StatusMethodNotAllowed, serve(routes, http.MethodGet, "/doorbell/on?camera=camera.door"))
		assert.Empty(t, handler.doorbellCalls)
	})
}
