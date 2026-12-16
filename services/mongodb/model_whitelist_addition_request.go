package mongodb

type WhitelistAdditionRequest struct {
	DbInstanceId *string   `json:"-"`
	SecurityIps  []*string `json:"securityIps,omitempty"`
}
