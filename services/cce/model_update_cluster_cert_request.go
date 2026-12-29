package cce

type UpdateClusterCertRequest struct {
	ClusterID                 *string                    `json:"-"`
	ConfigureAPIServerCertSAN *ConfigureAPIServerCertSAN `json:"configureAPIServerCertSAN,omitempty"`
}
