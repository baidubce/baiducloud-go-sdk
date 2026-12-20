package rabbitmq

type UpdatebrokerDiskCapacityRequest struct {
	ClusterId   *string   `json:"-"`
	StorageSize *int32    `json:"storageSize,omitempty"`
	CouponIds   []*string `json:"couponIds,omitempty"`
	IsAutoPay   *bool     `json:"isAutoPay,omitempty"`
}
