package rabbitmq

type Cluster struct {
	ClusterId           *string   `json:"clusterId,omitempty"`
	ClusterSid          *string   `json:"clusterSid,omitempty"`
	Name                *string   `json:"name,omitempty"`
	Region              *string   `json:"region,omitempty"`
	RabbitmqType        *string   `json:"type,omitempty"`
	Mode                *string   `json:"mode,omitempty"`
	State               *string   `json:"state,omitempty"`
	RabbitmqVersion     *string   `json:"rabbitmqVersion,omitempty"`
	ZoneNames           []*string `json:"zoneNames,omitempty"`
	Payment             *string   `json:"payment,omitempty"`
	PublicAccessEnabled *bool     `json:"publicAccessEnabled,omitempty"`
	AuthenticationModes []*string `json:"authenticationModes,omitempty"`
	Tags                []*Tag    `json:"tags,omitempty"`
	CreateTime          *string   `json:"createTime,omitempty"`
	ExpireTime          *string   `json:"expireTime,omitempty"`
}
