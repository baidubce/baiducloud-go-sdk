package cloudflow

type ListSourceConfig struct {
	Provider           *string   `json:"provider,omitempty"`
	Ak                 *string   `json:"ak,omitempty"`
	Sk                 *string   `json:"sk,omitempty"`
	SessionToken       *string   `json:"sessionToken,omitempty"`
	Endpoint           *string   `json:"endpoint,omitempty"`
	Region             *string   `json:"region,omitempty"`
	Bucket             *string   `json:"bucket,omitempty"`
	ListFileURL        []*string `json:"listFileURL,omitempty"`
	ObjectListLocation *string   `json:"objectListLocation,omitempty"`
	ManifestURL        *string   `json:"manifestURL,omitempty"`
	KeepPath           *int32    `json:"keepPath,omitempty"`
}
