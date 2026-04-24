package handler

import (
	"5g-core-v1/smf/dto"
	"5g-core-v1/smf/service"
	"encoding/json"
	"net/http"
)

type SessionHandler struct{
	svc	*service.SMFService
}

func NewSessionHandler(svc *service.SMFService) *SessionHandler {
	return &SessionHandler{svc}
}

func (h *SessionHandler) RegisterRoutes() {
	http.HandleFunc("/session", h.createSession)
}

func (h *SessionHandler) createSession(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSessionRequest
	json.NewDecoder(r.Body).Decode(&req)

	session, _ := h.svc.CreateSession(req.SUPI, req.DNN)

	res := dto.CreateSessionResponse{
		SessionID: session.ID,
		UEIP: session.UEIP,
	}

	json.NewEncoder(w).Encode(res)
}