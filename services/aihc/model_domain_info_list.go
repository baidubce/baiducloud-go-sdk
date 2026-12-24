package aihc

type DomainInfoList struct {
	Domains    []*DomainInfo  `json:"domains,omitempty"`
	WebDomains *WebDomainConf `json:"webDomains,omitempty"`
}
