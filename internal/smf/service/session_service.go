package service

import (
	"5g-core-v1/smf/client"
	"5g-core-v1/smf/model"
	"5g-core-v1/smf/repository"
	"math/rand"
	"strconv"
)

type SMFService struct {
	repo 	*repository.SessionRepo
	udm 	*client.UDMClient
	pcf		*client.PCFClient
	upf 	*client.UPFClient
}

func NewSMFService(
	repo 	*repository.SessionRepo,
	udm 	*client.UDMClient,
	pcf		*client.PCFClient,
	upf 	*client.UPFClient,
) *SMFService {
	return &SMFService{repo, udm, pcf, upf}
}

func (s *SMFService) CreateSession(supi string, dnn string) (*model.Session, error) {
	// check subscription 
	ok := s.udm.GetSubScription(supi, dnn)
	if !ok {
		return nil, nil
	}

	// get policy 
	qos := s.pcf.GetPolicy(supi)

	// alloc IP 
	ip := generateIP()

	// create session 
	session := &model.Session{
		SUPI: supi,
		DNN: dnn,
		UEIP: ip,
		State: "ACTIVE",
		QoSFlows: qos,
	}

	id := s.repo.Save(session)

	// push to upf
	s.upf.CreateRules(id)

	return session, nil
}

func generateIP() string {
	return "10.0.0." + strconv.Itoa(rand.Intn(200)+1)
}