package kms

type ListSecretsRequest struct {
	Action   *string         `json:"-"`
	PageNo   *int32          `json:"pageNo,omitempty"`
	PageSize *int32          `json:"pageSize,omitempty"`
	Filters  []*SecretFilter `json:"filters,omitempty"`
}

type SecretFilter struct {
	KeywordType *string   `json:"keywordType,omitempty"`
	Keyword     []*string `json:"keyword,omitempty"`
}
