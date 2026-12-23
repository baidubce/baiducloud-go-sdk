package rabbitmq

type AccessEndpoint struct {
	EncryptionInTransit *string `json:"encryptionInTransit,omitempty"`
	Endpoint            *string `json:"endpoint,omitempty"`
	MessagingProtocol   *string `json:"messagingProtocol,omitempty"`
	AuthenticationMode  *string `json:"authenticationMode,omitempty"`
}
