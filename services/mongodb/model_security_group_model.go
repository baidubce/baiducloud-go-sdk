package mongodb

type SecurityGroupModel struct {
	ShortId *string `json:"shortId,omitempty"`
	Uuid    *string `json:"uuid,omitempty"`
	Name    *string `json:"name,omitempty"`
	Desc    *string `json:"desc,omitempty"`
	VpcId   *string `json:"vpcId,omitempty"`
}
