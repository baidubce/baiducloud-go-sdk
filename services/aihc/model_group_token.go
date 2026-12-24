package aihc

type GroupToken struct {
	Serveless   *string `json:"serveless,omitempty"`
	ServelessId *string `json:"servelessId,omitempty"`
	Internal    *string `json:"internal,omitempty"`
	External    *string `json:"external,omitempty"`
}
