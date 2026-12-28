package apm

type EvalDatasource struct {
	Granule                   *string   `json:"granule,omitempty"`
	SessionIdleTimeoutSeconds *int32    `json:"sessionIdleTimeoutSeconds,omitempty"`
	Services                  []*string `json:"services,omitempty"`
	Filter                    *string   `json:"filter,omitempty"`
	FilterTarget              *string   `json:"filterTarget,omitempty"`
}
