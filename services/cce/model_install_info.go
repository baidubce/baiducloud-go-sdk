package cce

type InstallInfo struct {
	AllowInstall *string `json:"allowInstall,omitempty"`
	Message      *string `json:"message,omitempty"`
}
