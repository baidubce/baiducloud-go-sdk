package cce

type BLB struct {
	Id    *string `json:"id,omitempty"`
	VpcIP *string `json:"vpcIP,omitempty"`
	Eip   *string `json:"eip,omitempty"`
}
