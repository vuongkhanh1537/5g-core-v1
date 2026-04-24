package store

import (
	"5g-code-v1/upf/model"
	"sync"
)

type RuleStore struct {
	PDRs map[int]model.PDR
	FARs map[int]model.FAR
	QERs map[int]model.QER
	mu	 sync.RWMutex
}

func NewRuleStore() *RuleStore {
	return &RuleStore{
		PDRs: make(map[int]model.PDR),
		FARs: make(map[int]model.FAR),
		QERs: make(map[int]model.QER),
	}
}

func (s *RuleStore) AddRule(pdr model.PDR, far model.FAR, qer model.QER) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.PDRs[pdr.ID] = pdr
	s.FARs[far.ID] = far
	s.QERs[qer.ID] = qer
}