package rds

type ResourceGroup struct {
	Name       *string `json:"name,omitempty"`
	Extra      *string `json:"extra,omitempty"`
	ParentUuid *string `json:"parentUuid,omitempty"`
	GroupId    *string `json:"groupId,omitempty"`
	AccountId  *string `json:"accountId,omitempty"`
	UserId     *string `json:"userId,omitempty"`
	CreateTime *string `json:"createTime,omitempty"`
	UpdateTime *string `json:"updateTime,omitempty"`
	DeleteTime *string `json:"deleteTime,omitempty"`
	BindTime   *string `json:"bindTime,omitempty"`
}
