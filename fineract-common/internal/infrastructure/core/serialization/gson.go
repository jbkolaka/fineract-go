package serialization

import "encoding/json"

type Gson struct{}

func NewGson() *Gson { return &Gson{} }

func (g *Gson) FromJSONBoolMap(s string) (map[string]bool, error) {
	var m map[string]bool
	return m, json.Unmarshal([]byte(s), &m)
}

func (g *Gson) FromJSONStringMap(s string) (map[string]string, error) {
	var m map[string]string
	return m, json.Unmarshal([]byte(s), &m)
}

func (g *Gson) FromJSONObjectMap(s string) (map[string]interface{}, error) {
	var m map[string]interface{}
	return m, json.Unmarshal([]byte(s), &m)
}

func (g *Gson) FromJSON(s string, v interface{}) error {
	return json.Unmarshal([]byte(s), v)
}

func (g *Gson) ToJSON(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func (g *Gson) Parse(s string) (map[string]interface{}, error) {
	var m map[string]interface{}
	return m, json.Unmarshal([]byte(s), &m)
}