package mongodb

type ModifySecurityGroupBindOrUnbindRequest struct {
	InstanceId       *string   `json:"-"`
	Action           *string   `json:"action,omitempty"`
	SecurityGroupIds []*string `json:"securityGroupIds,omitempty"`
}
