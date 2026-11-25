package rds

type Dict struct {
	EntryHost *string `json:"entryHost,omitempty"`
	EntryPort *int32  `json:"entryPort,omitempty"`
	VnetIp    *string `json:"vnetIp,omitempty"`
	InetIp    *string `json:"inetIp,omitempty"`
	EipStatus *string `json:"eipStatus,omitempty"`
}
