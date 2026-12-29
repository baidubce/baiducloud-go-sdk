package cce

type AIInfraOption struct {
	ServerLessRelayIP *string `json:"serverLessRelayIP,omitempty"`
	ServerLessRelayPW *string `json:"serverLessRelayPW,omitempty"`
	HostsFile         *string `json:"hostsFile,omitempty"`
	TemplateID        *string `json:"templateID,omitempty"`
	ClusterName       *string `json:"clusterName,omitempty"`
}
