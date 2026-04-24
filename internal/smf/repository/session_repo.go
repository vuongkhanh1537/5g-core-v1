package repository

import (
	"5g-core-v1/smf/model"
	"sync"
)

type SessionRepo struct {
	data 	map[int]*model.Session
	mu		sync.Mutex
	id		int
}

func NewSessionRepo() *SessionRepo {
	return &SessionRepo{
		data: make(map[int]*model.Session),
	}
}

func (r *SessionRepo) Save(s *model.Session) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.id++
	s.ID = r.id
	r.data[s.ID] = s

	return s.ID
}

func (r *SessionRepo) Find(id int) *model.Session {
	return r.data[id]
}