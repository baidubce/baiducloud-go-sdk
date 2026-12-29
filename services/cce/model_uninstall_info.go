package cce

type UninstallInfo struct {
	AllowUninstall *string `json:"allowUninstall,omitempty"`
	Message        *string `json:"message,omitempty"`
}
