package service

import (
	"5g-core-v1/smf/client"
	"5g-core-v1/smf/repository"
	"testing"
)

func TestCreateSession(t *testing.T) {
	repo := repository.NewSessionRepo()
	svc := NewSMFService(
		repo,
		&client.UDMClient{},
		&client.PCFClient{},
		&client.UPFClient{},
	)

	session, err := svc.CreateSession("user1", "internet")

	if err != nil {
		t.Fatal(err)
	}

	if session == nil {
		t.Fatal("session is nil")
	}

	if session.UEIP == "" {
		t.Fatal("IP not assigned")
	}
}