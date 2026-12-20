package rabbitmq

type UpdateBrokerNodeTypeRequest struct {
	ClusterId *string   `json:"-"`
	NodeType  *string   `json:"nodeType,omitempty"`
	CouponIds []*string `json:"couponIds,omitempty"`
	IsAutoPay *bool     `json:"isAutoPay,omitempty"`
}
