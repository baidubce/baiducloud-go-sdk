package waf

type InstanceListRequest struct {
	Domain       *string `json:"-"`
	PageNo       *string `json:"-"`
	PageSize     *string `json:"-"`
	Status       *int32  `json:"-"`
	InstanceName *string `json:"-"`
	InstanceId   *string `json:"-"`
	WafType      *string `json:"-"`
}
