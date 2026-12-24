package aihc

type PFSConfig struct {
	InstanceId    *string   `json:"instanceId,omitempty"`
	SourcePath    *string   `json:"sourcePath,omitempty"`
	InstanceType  *string   `json:"instanceType,omitempty"`
	HostMountPath *string   `json:"hostMountPath,omitempty"`
	MountTargetId []*string `json:"mountTargetId,omitempty"`
	ClusterIP     *string   `json:"clusterIP,omitempty"`
	ClientID      *string   `json:"clientID,omitempty"`
	ClusterPort   *string   `json:"clusterPort,omitempty"`
}
