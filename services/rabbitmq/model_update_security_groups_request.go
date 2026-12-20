package rabbitmq

type UpdateSecurityGroupsRequest struct {
	ClusterId        *string   `json:"-"`
	SecurityGroupIds []*string `json:"securityGroupIds,omitempty"`
}
