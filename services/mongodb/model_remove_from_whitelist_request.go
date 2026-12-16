package mongodb

type RemoveFromWhitelistRequest struct {
	DbInstanceId *string   `json:"-"`
	SecurityIps  []*string `json:"securityIps,omitempty"`
}
