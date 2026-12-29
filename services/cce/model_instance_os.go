package cce

type InstanceOS struct {
	ImageType *string `json:"imageType,omitempty"`
	ImageName *string `json:"imageName,omitempty"`
	OsType    *string `json:"osType,omitempty"`
	OsName    *string `json:"osName,omitempty"`
	OsVersion *string `json:"osVersion,omitempty"`
	OsArch    *string `json:"osArch,omitempty"`
	OsBuild   *string `json:"osBuild,omitempty"`
}
