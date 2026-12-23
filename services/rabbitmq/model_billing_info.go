package rabbitmq

type BillingInfo struct {
	Payment             *string `json:"payment,omitempty"`
	TimeLength          *int32  `json:"timeLength,omitempty"`
	TimeUnit            *string `json:"timeUnit,omitempty"`
	ExpireTime          *string `json:"expireTime,omitempty"`
	AutoRenewEnabled    *bool   `json:"autoRenewEnabled,omitempty"`
	AutoRenewTimeLength *int32  `json:"autoRenewTimeLength,omitempty"`
	AutoRenewTimeUnit   *string `json:"autoRenewTimeUnit,omitempty"`
}
