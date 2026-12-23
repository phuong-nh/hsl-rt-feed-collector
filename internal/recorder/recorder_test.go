package recorder

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func at(clock string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, "2026-12-23T"+clock+"Z")
	if err != nil {
		panic(err)
	}
	return t
}

func readFile(t *testing.T, parts ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func record(t *testing.T, dir string, messages ...Message) {
	t.Helper()
	r := New(dir, len(messages))
	for _, m := range messages {
		r.Push(m)
	}
	r.Close()
	if err := r.Run(); err != nil {
		t.Fatal(err)
	}
	if c := r.Counters(); c.Written != int64(len(messages)) || c.Dropped != 0 || c.Queued != 0 {
		t.Fatalf("counters = %+v, want %d written", c, len(messages))
	}
}

func TestPayloadIsUnchanged(t *testing.T) {
	dir := t.TempDir()
	payload := "{\"VP\": {\"desi\":\"Ä\\u00e4\",  \"spd\":0.00}}\xff\x00"
	record(t, dir, Message{at("16:00:00.000000001"), "/hfp/v2/a", []byte(payload)})

	got := readFile(t, dir, "date=2026-12-23", "hour=16", "hfp-160000.tsv")
	want := "1798041600000000001\t/hfp/v2/a\t" + payload + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNewFileEachHour(t *testing.T) {
	dir := t.TempDir()
	record(t, dir,
		Message{at("16:59:58.5"), "a", []byte("1")},
		Message{at("16:59:59.999999999"), "a", []byte("2")},
		Message{at("17:00:00"), "a", []byte("3")},
		Message{at("16:59:59"), "a", []byte("4")},
	)

	day := filepath.Join(dir, "date=2026-12-23")
	if got, want := readFile(t, day, "hour=16", "hfp-165958.tsv"),
		"1798045198500000000\ta\t1\n1798045199999999999\ta\t2\n"; got != want {
		t.Errorf("hour 16: got %q, want %q", got, want)
	}
	if got, want := readFile(t, day, "hour=17", "hfp-170000.tsv"),
		"1798045200000000000\ta\t3\n1798045199000000000\ta\t4\n"; got != want {
		t.Errorf("hour 17: got %q, want %q", got, want)
	}
}

func TestExistingFileIsNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	m := Message{at("16:00:00"), "a", []byte("first")}
	record(t, dir, m)

	r := New(dir, 1)
	r.Push(Message{m.ReceivedAt, "a", []byte("second")})
	r.Close()
	if err := r.Run(); err == nil {
		t.Error("Run succeeded, want an error")
	}
	if got, want := readFile(t, dir, "date=2026-12-23", "hour=16", "hfp-160000.tsv"),
		"1798041600000000000\ta\tfirst\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFullQueueDropsWithoutBlocking(t *testing.T) {
	r := New(t.TempDir(), 2)
	for range 5 {
		r.Push(Message{at("16:00:00"), "a", nil})
	}
	if c := r.Counters(); c.Received != 5 || c.Dropped != 3 || c.Queued != 2 {
		t.Errorf("counters = %+v, want 5 received, 3 dropped, 2 queued", c)
	}
}
