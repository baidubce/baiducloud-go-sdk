package cce

type InstancePreChargingOption struct {
	PurchaseTime      *int32  `json:"purchaseTime,omitempty"`
	PurchaseTimeUnit  *string `json:"purchaseTimeUnit,omitempty"`
	AutoRenew         *bool   `json:"autoRenew,omitempty"`
	AutoRenewTimeUnit *string `json:"autoRenewTimeUnit,omitempty"`
	AutoRenewTime     *int32  `json:"autoRenewTime,omitempty"`
}
