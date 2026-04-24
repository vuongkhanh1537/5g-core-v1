package model

type Session struct {
	ID		int
	SUPI	string
	DNN		string
	UEIP	string
	State	string

	QoSFlows	[]QoSFlow
}

type QoSFlow struct {
	QFI			int
	FiveQI		int
	Priority	int
}