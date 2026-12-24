package aihc

type PDMode struct {
	Enable *bool   `json:"enable,omitempty"`
	Arch   *string `json:"arch,omitempty"`
	Role   *string `json:"role,omitempty"`
}
