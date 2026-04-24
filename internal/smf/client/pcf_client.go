package client

import "5g-core-v1/smf/model"

type PCFClient struct{}

func (c *PCFClient) GetPolicy(supi string) []model.QoSFlow {
	return []model.QoSFlow{
		{
			QFI: 1,
			FiveQI: 9,
			Priority: 5,
		},
	}
}