package rabbitmq

type Action struct {
	Name       *string      `json:"name,omitempty"`
	ActionId   *string      `json:"actionId,omitempty"`
	Status     *string      `json:"status,omitempty"`
	Operations []*Operation `json:"operations,omitempty"`
}
