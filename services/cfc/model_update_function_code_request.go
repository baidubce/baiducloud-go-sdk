package cfc

type UpdateFunctionCodeRequest struct {
	FunctionName *string `json:"-"`
	ZipFile      *string `json:"ZipFile,omitempty"`
	BosBucket    *string `json:"BosBucket,omitempty"`
	BosObject    *string `json:"BosObject,omitempty"`
	Publish      *bool   `json:"Publish,omitempty"`
	DryRun       *bool   `json:"DryRun,omitempty"`
}
