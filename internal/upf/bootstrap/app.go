package bootstrap

import (
	"5g-code-v1/upf/handler"
	"5g-code-v1/upf/service"
	"5g-code-v1/upf/store"
	"net/http"
)

func Start() {
	st := store.NewRuleStore()
	svc := service.NewUPFService(st)
	h := handler.NewHandler(svc)

	h.RegisterRoutes()

	http.ListenAndServe(":8081", nil)
}