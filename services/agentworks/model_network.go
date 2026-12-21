package agentworks

type Network struct {
	AllowInternetAccess *bool     `json:"allowInternetAccess,omitempty"`
	AllowOut            []*string `json:"allowOut,omitempty"`
	DenyOut             []*string `json:"denyOut,omitempty"`
	CrossVpc            *CrossVPC `json:"crossVpc,omitempty"`
}
