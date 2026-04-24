package bootstrap

import (
	"5g-core-v1/smf/client"
	"5g-core-v1/smf/handler"
	"5g-core-v1/smf/repository"
	"5g-core-v1/smf/service"
	"net/http"
)

func Start() {
	repo := repository.NewSessionRepo()
	udm := &client.UDMClient{}
	pcf := &client.PCFClient{}
	upf := &client.UPFClient{}

	svc := service.NewSMFService(repo, udm, pcf, upf)
	h := handler.NewSessionHandler(svc)

	h.RegisterRoutes()

	http.ListenAndServe(":8080", nil)
}