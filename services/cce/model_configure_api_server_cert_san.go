package cce

type ConfigureAPIServerCertSAN struct {
	ClusterID        *string   `json:"clusterID,omitempty"`
	ApiServerCertSAN []*string `json:"apiServerCertSAN,omitempty"`
}
