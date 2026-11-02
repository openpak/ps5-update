package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil || c.Version != "13.60" || c.Addr != ":8080" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestOverrideAndReject(t *testing.T) {
	c, err := Load(env(map[string]string{"PS5_UPDATE_VERSION": "10.01"}))
	if err != nil || c.Version != "10.01" {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := Load(env(map[string]string{"PS5_UPDATE_VERSION": "<x>"})); err == nil {
		t.Fatal("accepted bad version")
	}
}
