package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTheSecurityGroupListInTheWhitelistResponse struct {
	bce.BaseResponse
	SecurityGroups        []*SecurityGroupModel `json:"securityGroups,omitempty"`
	SecurityGroupsShortId *string               `json:"securityGroups[].shortId,omitempty"`
	SecurityGroupsUuid    *string               `json:"securityGroups[].uuid,omitempty"`
	SecurityGroupsName    *string               `json:"securityGroups[].name,omitempty"`
	SecurityGroupsDesc    *string               `json:"securityGroups[].desc,omitempty"`
	SecurityGroupsVpcId   *string               `json:"securityGroups[].vpcId,omitempty"`
}
