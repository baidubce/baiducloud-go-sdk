package cce

type DeleteOption struct {
	DeleteResource      *bool `json:"deleteResource,omitempty"`
	DeleteCDSSnapshot   *bool `json:"deleteCDSSnapshot,omitempty"`
	MoveOut             *bool `json:"moveOut,omitempty"`
	DrainNode           *bool `json:"drainNode,omitempty"`
	Rebuild             *bool `json:"rebuild,omitempty"`
	BatchRefundResource *bool `json:"batchRefundResource,omitempty"`
}
