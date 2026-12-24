package aihc

type AccessIPConf struct {
	Internal *string `json:"internal,omitempty"`
	External *string `json:"external,omitempty"`
}
