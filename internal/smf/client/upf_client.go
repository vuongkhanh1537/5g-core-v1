package client

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type UPFClient struct{}

func (c *UPFClient) CreateRules(sessionID int) {
	req := map[string]interface{}{
		"PDR": map[string]interface{}{
			"ID": sessionID,
		},
		"FAR": map[string]interface{}{
			"ID": sessionID,
			"Action": "FORWARD",
			"DestIP": "8.8.8.8",
		},
		"QER": map[string]interface{}{
			"ID": sessionID,
			"QFI": 1,
		},
	}

	body, _ := json.Marshal(req)

	http.Post("http://localhost:8081/rule", "application/json", bytes.NewBuffer(body))
}