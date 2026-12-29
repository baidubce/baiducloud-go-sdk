package cce

type EIPOption struct {
	EipName         *string `json:"eipName,omitempty"`
	EipChargeType   *string `json:"eipChargeType,omitempty"`
	EipPurchaseType *string `json:"eipPurchaseType,omitempty"`
	EipBandwidth    *int32  `json:"eipBandwidth,omitempty"`
}
