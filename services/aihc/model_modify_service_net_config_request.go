package aihc

type ModifyServiceNetConfigRequest struct {
	ServiceId    *string `json:"-"`
	PublicAccess *bool   `json:"-"`
	Eip          *string `json:"-"`
}
