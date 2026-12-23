package rabbitmq

type SwitchClusterPublicAccessRequest struct {
	ClusterId           *string `json:"-"`
	PublicAccessEnabled *bool   `json:"publicAccessEnabled,omitempty"`
}
