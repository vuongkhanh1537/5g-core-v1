package dto

type CreateSessionRequest struct {
	SUPI	string	`json:"supi"`
	DNN		string	`json:"dnn"`
}

type CreateSessionResponse struct {
	SessionID	int		`json:"session_id"`
	UEIP		string	`json:"ue_ip"`
}