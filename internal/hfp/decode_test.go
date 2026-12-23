package hfp

import "testing"

func TestDecode(t *testing.T) {
	payload := []byte(`{"VP":{"desi":"M2","veh":161,"tst":"2026-12-23T05:48:21.756Z",
		"spd":0.00,"lat":null,"line":"17","stop":1413158}}`)

	eventType, event, err := Decode(payload)
	if err != nil {
		t.Fatal(err)
	}
	if eventType != VehiclePosition || event.Designation != "M2" || event.Line.String() != "17" {
		t.Errorf("got %s %+v", eventType, event)
	}
	if event.Speed == nil || *event.Speed != 0 {
		t.Error("a speed of 0 should be kept")
	}
	if event.Lat != nil {
		t.Error("a null latitude should be nil")
	}
	if event.Stop.String() != "1413158" {
		t.Error("wrong stop")
	}
}

// The documented forms (integer line, string stop) must decode too.
func TestDecodeDocumentedTypes(t *testing.T) {
	_, event, err := Decode([]byte(`{"VP":{"line":264,"stop":"1520703"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if event.Line.String() != "264" || event.Stop.String() != "1520703" {
		t.Errorf("got line %q, stop %q", event.Line, event.Stop)
	}
}

func TestDecodeKeepsUnknownFields(t *testing.T) {
	_, event, err := Decode([]byte(`{"VJA":{"veh":1,"block":11370}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(event.Extra); got != `{"block":11370}` {
		t.Errorf("got extra %s", got)
	}

	_, event, err = Decode([]byte(`{"VP":{"veh":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	if event.Extra != nil {
		t.Errorf("got extra %s, want nil", event.Extra)
	}
}

func TestDecodeRejectsBadInput(t *testing.T) {
	for _, payload := range []string{``, `{}`, `{"VP":`, `{"VP":{},"DUE":{}}`} {
		if _, _, err := Decode([]byte(payload)); err == nil {
			t.Errorf("Decode(%q): want an error", payload)
		}
	}
}
