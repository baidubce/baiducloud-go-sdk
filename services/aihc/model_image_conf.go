package aihc

type ImageConf struct {
	ImageType *int32  `json:"imageType,omitempty"`
	ImageUrl  *string `json:"imageUrl,omitempty"`
	Username  *string `json:"username,omitempty"`
	Password  *string `json:"password,omitempty"`
}
