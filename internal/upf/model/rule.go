package model

type PacketFilter struct {
	SrcIP	string
	DstIP	string
	SrcPort	int
	DstPort	int
	Proto	string
}

type PDR struct { // packet detection rules, match traffic
	ID		int
	Filters	[]PacketFilter
	FARID	int	
	QERID	int
}

type FAR struct { // forwarding action rules, how to handle this packet
	ID		int
	Action	string
	DestIP	string
}

type QER struct { // QoS enforcement rules
	ID		int
	QFI		int
	MBR		int64
}