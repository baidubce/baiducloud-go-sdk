package kms

type ListSecretsRequest struct {
	Action             *string        `json:"-"`
	PageNo             *int32         `json:"pageNo,omitempty"`
	PageSize           *int32         `json:"pageSize,omitempty"`
	Filters            []*interface{} `json:"filters,omitempty"`
	FiltersKeywordType *string        `json:"filters[].keywordType,omitempty"`
	FiltersKeyword     []*string      `json:"filters[].keyword,omitempty"`
}
