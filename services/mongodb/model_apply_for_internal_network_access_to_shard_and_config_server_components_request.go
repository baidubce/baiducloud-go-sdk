package mongodb

type ApplyForInternalNetworkAccessToShardAndConfigServerComponentsRequest struct {
	InstanceId      *string   `json:"-"`
	DbInstanceId    *string   `json:"dbInstanceId,omitempty"`
	NodeIds         []*string `json:"nodeIds,omitempty"`
	AccountPassword *string   `json:"accountPassword,omitempty"`
}
