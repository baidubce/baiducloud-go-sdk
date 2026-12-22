package rabbitmq

type SwitchClusterPublicAccessRequest struct {
	ClusterId       *string `json:"-"`
	PublicIpEnabled *bool   `json:"publicIpEnabled,omitempty"`
}
