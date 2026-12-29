package cce

type SecurityGroup struct {
	CustomSecurityGroups           *string `json:"customSecurityGroups,omitempty"`
	EnableCCERequiredSecurityGroup *bool   `json:"enableCCERequiredSecurityGroup,omitempty"`
	EnableCCEOptionalSecurityGroup *bool   `json:"enableCCEOptionalSecurityGroup,omitempty"`
}
