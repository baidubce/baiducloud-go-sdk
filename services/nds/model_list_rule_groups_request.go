package nds

type ListRuleGroupsRequest struct {
	Marker  *string `json:"-"`
	MaxKeys *int32  `json:"-"`
}
