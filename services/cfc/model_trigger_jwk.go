package cfc

type TriggerJwk struct {
	Kty *string `json:"kty,omitempty"`
	Kid *string `json:"kid,omitempty"`
	Alg *string `json:"alg,omitempty"`
	Use *string `json:"use,omitempty"`
	N   *string `json:"n,omitempty"`
	E   *string `json:"e,omitempty"`
	Crv *string `json:"crv,omitempty"`
	X   *string `json:"x,omitempty"`
	Y   *string `json:"y,omitempty"`
	K   *string `json:"k,omitempty"`
}
