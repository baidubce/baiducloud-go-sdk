package aihc

type DomainInfo struct {
	Address   *string   `json:"address,omitempty"`
	Protocols []*string `json:"protocols,omitempty"`
}
