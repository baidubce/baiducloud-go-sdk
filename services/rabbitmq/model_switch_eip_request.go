package rabbitmq

type SwitchEipRequest struct {
	ClusterId       *string `json:"-"`
	PublicIpEnabled *bool   `json:"publicIpEnabled,omitempty"`
}
