package aihc

type DataSetConfig struct {
	DatasetId   *string      `json:"datasetId,omitempty"`
	VersionId   *string      `json:"versionId,omitempty"`
	Source      *string      `json:"source,omitempty"`
	StorageType *string      `json:"storageType,omitempty"`
	Pfs         *PFSConfig   `json:"pfs,omitempty"`
	Bos         *BOSConfig   `json:"bos,omitempty"`
	Pfsl3       *PFSL3Config `json:"pfsl3,omitempty"`
}
