package rabbitmq

type Billing struct {
	Payment             *string   `json:"payment,omitempty"`
	TimeLength          *int32    `json:"timeLength,omitempty"`
	TimeUnit            *string   `json:"timeUnit,omitempty"`
	AutoRenewEnabled    *bool     `json:"autoRenewEnabled,omitempty"`
	AutoRenewTimeLength *int32    `json:"autoRenewTimeLength,omitempty"`
	AutoRenewTimeUnit   *string   `json:"autoRenewTimeUnit,omitempty"`
	CouponIds           []*string `json:"couponIds,omitempty"`
	IsAutoPay           *bool     `json:"isAutoPay,omitempty"`
}
