package aihc

type VolumnConf struct {
	VolumeType *string         `json:"volumeType,omitempty"`
	VolumnName *string         `json:"volumnName,omitempty"`
	Dynamic    *bool           `json:"dynamic,omitempty"`
	Pfs        *PFSConfig      `json:"pfs,omitempty"`
	Hostpath   *HostPathConfig `json:"hostpath,omitempty"`
	Bos        *BOSConfig      `json:"bos,omitempty"`
	Cfs        *CFSConfig      `json:"cfs,omitempty"`
	Cds        *CDSConfig      `json:"cds,omitempty"`
	Dataset    *DataSetConfig  `json:"dataset,omitempty"`
	Nfs        *NFSConfig      `json:"nfs,omitempty"`
	Pfsl3      *PFSL3Config    `json:"pfsl3,omitempty"`
}
