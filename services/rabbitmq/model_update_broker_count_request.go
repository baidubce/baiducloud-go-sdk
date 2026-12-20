package rabbitmq

type UpdateBrokerCountRequest struct {
	ClusterId           *string   `json:"-"`
	NumberOfBrokerNodes *int32    `json:"numberOfBrokerNodes,omitempty"`
	CouponIds           []*string `json:"couponIds,omitempty"`
	IsAutoPay           *bool     `json:"isAutoPay,omitempty"`
}
