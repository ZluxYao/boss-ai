package config

import "testing"

func TestAddressCandidates(t *testing.T) {
	values := AddressCandidates("127.0.0.1:17890")
	if len(values) != 5 || values[0] != "127.0.0.1:17890" || values[4] != "127.0.0.1:17894" {
		t.Fatalf("unexpected candidates: %#v", values)
	}
}
