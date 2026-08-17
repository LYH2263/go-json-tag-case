package apiuser

import (
	"encoding/json"
	"testing"
)

func TestUnmarshalUserID(t *testing.T) {
	var u User
	if err := json.Unmarshal([]byte(`{"user_id":"x"}`), &u); err != nil {
		t.Fatal(err)
	}
	if u.ID != "x" {
		t.Fatalf("got %q", u.ID)
	}
}
