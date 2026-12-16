package mongodb

type ChangeAccountPasswordRequest struct {
	DbInstanceId    *string `json:"-"`
	AccountPassword *string `json:"accountPassword,omitempty"`
	AccountName     *string `json:"accountName,omitempty"`
}
