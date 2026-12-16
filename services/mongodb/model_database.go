package mongodb

type Database struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}
