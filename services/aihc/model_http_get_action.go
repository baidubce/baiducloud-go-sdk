package aihc

type HTTPGetAction struct {
	Path *string `json:"path,omitempty"`
	Port *int32  `json:"port,omitempty"`
}
