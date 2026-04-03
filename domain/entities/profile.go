package entities

import "encoding/json"

type Profile struct {
	ID        string                 `json:"id"`
	Email     string                 `json:"email,omitempty"`
	Name      string                 `json:"name,omitempty"`
	AvatarURL string                 `json:"avatar_url,omitempty"`
	Extra     map[string]interface{} `json:"-"`
}

func (p *Profile) SetExtraField(key string, value interface{}) {
	if p.Extra == nil {
		p.Extra = make(map[string]interface{})
	}
	p.Extra[key] = value
}

func (p *Profile) GetExtraFields() map[string]interface{} {
	return p.Extra
}

func (p *Profile) MarshalJSON() ([]byte, error) {
	type Alias Profile
	aux := struct {
		Alias
		Extra map[string]interface{} `json:",inline"`
	}{
		Alias: Alias(*p),
		Extra: p.Extra,
	}
	return json.Marshal(aux)
}
