package cce

type ContainerdConfig struct {
	DataRoot           *string   `json:"dataRoot,omitempty"`
	RegistryMirrors    []*string `json:"registryMirrors,omitempty"`
	InsecureRegistries []*string `json:"insecureRegistries,omitempty"`
}
