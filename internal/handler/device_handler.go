package handler

import (
	"device-param-hub/internal/websocket"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type DeviceHandler struct {
	wsManager *websocket.Manager
}

func NewDeviceHandler(wsManager *websocket.Manager) *DeviceHandler {
	return &DeviceHandler{wsManager: wsManager}
}

func (h *DeviceHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.wsManager.HandleUpgrade(w, r)
}

func (h *DeviceHandler) ListDevices(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	devices := h.wsManager.ListDevices()
	writeJSON(w, http.StatusOK, devices)
}
