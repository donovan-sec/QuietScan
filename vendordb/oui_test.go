package vendordb

import "testing"

func TestParseOUIJSONNormalizesAssignment(t *testing.T) {
	body := []byte(`[{"assignment":"286FB9","organizationName":"Nokia"}]`)
	db, err := parseOUIJSON(body)
	if err != nil {
		t.Fatal(err)
	}
	if db["28:6F:B9"] != "Nokia" {
		t.Fatalf("assignment was not normalized to AA:BB:CC, got %#v", db)
	}
	if _, ok := db["286FB9"]; ok {
		t.Fatal("raw assignment key was stored")
	}
}

func TestParseOUIJSONSimpleMap(t *testing.T) {
	body := []byte(`{"00-00-00":"XEROX","00:00:01":"XEROX"}`)
	db, err := parseOUIJSON(body)
	if err != nil {
		t.Fatal(err)
	}
	if db["00:00:00"] != "XEROX" || db["00:00:01"] != "XEROX" {
		t.Fatalf("simple map keys were not normalized, got %#v", db)
	}
}
