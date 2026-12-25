package kms

type ListSecretsRequest struct {
	PageNo   *int32          `json:"pageNo,omitempty"`
	PageSize *int32          `json:"pageSize,omitempty"`
	Filters  []*SecretFilter `json:"filters,omitempty"`
}
