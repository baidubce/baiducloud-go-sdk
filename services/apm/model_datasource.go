package apm

type Datasource struct {
	Services []*string `json:"services,omitempty"`
	Filter   *string   `json:"filter,omitempty"`
}
