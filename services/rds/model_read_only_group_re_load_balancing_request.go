package rds

type ReadOnlyGroupReLoadBalancingRequest struct {
	SourceAppId *string `json:"-"`
	RoGroupId   *string `json:"-"`
}
