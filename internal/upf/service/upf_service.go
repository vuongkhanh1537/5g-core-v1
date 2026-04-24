package service

import (
	"5g-code-v1/upf/model"
	"5g-code-v1/upf/store"
	"log"
)

type UPFService struct {
	store *store.RuleStore
}

func NewUPFService(store *store.RuleStore) *UPFService {
	return &UPFService{store: store}
}

func (u *UPFService) InstallRule(pdr model.PDR, far model.FAR, qer model.QER)  {
	u.store.AddRule(pdr, far, qer)
	log.Println("[UPF] Rule installed:", pdr.ID)
}