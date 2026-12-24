package cfc

type Code struct {
	ZipFile   *string `json:"ZipFile,omitempty"`
	BosBucket *string `json:"BosBucket,omitempty"`
	BosObject *string `json:"BosObject,omitempty"`
}
