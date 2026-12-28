package apm

type DatasetView struct {
	Id               *string       `json:"id,omitempty"`
	Name             *string       `json:"name,omitempty"`
	Description      *string       `json:"description,omitempty"`
	CreatedTimestamp *string       `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string       `json:"updatedTimestamp,omitempty"`
	LogStore         *LogStoreView `json:"logStore,omitempty"`
}
