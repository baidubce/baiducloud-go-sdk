package cce

type DockerConfig struct {
	DockerDataRoot     *string   `json:"dockerDataRoot,omitempty"`
	RegistryMirrors    []*string `json:"registryMirrors,omitempty"`
	InsecureRegistries []*string `json:"insecureRegistries,omitempty"`
	DockerLogMaxSize   *string   `json:"dockerLogMaxSize,omitempty"`
	DockerLogMaxFile   *string   `json:"dockerLogMaxFile,omitempty"`
	DockerBIP          *string   `json:"dockerBIP,omitempty"`
}
