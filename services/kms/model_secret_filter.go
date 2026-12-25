package kms

type SecretFilter struct {
	KeywordType *string   `json:"keywordType,omitempty"`
	Keyword     []*string `json:"keyword,omitempty"`
}
