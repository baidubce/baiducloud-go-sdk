package aihc

type BOSConfig struct {
	SourcePath     *string    `json:"sourcePath,omitempty"`
	Secret         *SecretRef `json:"secret,omitempty"`
	Version        *string    `json:"version,omitempty"`
	Region         *string    `json:"region,omitempty"`
	CacheLimitSize *int32     `json:"cacheLimitSize,omitempty"`
}
