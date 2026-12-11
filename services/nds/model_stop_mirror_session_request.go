package nds

type StopMirrorSessionRequest struct {
	TrafficMirrorSessionId *string `json:"-"`
	ClientToken            *string `json:"-"`
	Action                 *string `json:"-"`
}
