package handler

import (
	"5g-code-v1/upf/model"
	"5g-code-v1/upf/service"
	"encoding/json"
	"net/http"
)

type Handler struct {
	svc *service.UPFService
}

func NewHandler(svc *service.UPFService) *Handler{
	return &Handler{svc}
}

type InstallRuleRequest struct {
	PDR	model.PDR
	FAR model.FAR
	QER model.QER
}

func (h *Handler) RegisterRoutes() {
	http.HandleFunc("/rule", h.installRule)
}

func (h *Handler) installRule(w http.ResponseWriter, r *http.Request) {
	var req InstallRuleRequest
	json.NewDecoder(r.Body).Decode(&req)

	h.svc.InstallRule(req.PDR, req.FAR, req.QER)

	w.Write([]byte("OK"))
}