package cfc

type VpcConfig struct {
	VpcId            *string   `json:"VpcId,omitempty"`
	SubnetIds        []*string `json:"SubnetIds,omitempty"`
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty"`
}
