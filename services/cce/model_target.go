package cce

type Target struct {
	NodeName  *string `json:"nodeName,omitempty"`
	Namespace *string `json:"namespace,omitempty"`
	PodName   *string `json:"podName,omitempty"`
}
