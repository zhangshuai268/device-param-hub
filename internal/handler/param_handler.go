package handler

import (
	"device-param-hub/internal/model"
	"device-param-hub/internal/service"
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type ParamHandler struct {
	service *service.ParamService
}

func NewParamHandler(s *service.ParamService) *ParamHandler {
	return &ParamHandler{service: s}
}

func (h *ParamHandler) ListParams(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	deviceID := r.URL.Query().Get("deviceId")
	params, err := h.service.ListParams(deviceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, params)
}

func (h *ParamHandler) CreateParam(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var param model.Param
	if err := json.NewDecoder(r.Body).Decode(&param); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if param.DeviceID == "" || param.Name == "" {
		writeError(w, http.StatusBadRequest, "deviceId and name are required")
		return
	}
	if err := h.service.CreateParam(&param); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

func (h *ParamHandler) SendParam(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req struct {
		DeviceID   string   `json:"deviceId"`
		ParamNames []string `json:"paramNames"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DeviceID == "" || len(req.ParamNames) == 0 {
		writeError(w, http.StatusBadRequest, "deviceId and paramNames are required")
		return
	}

	err := h.service.SendParams(req.DeviceID, req.ParamNames)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "params sent and confirmed"})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
