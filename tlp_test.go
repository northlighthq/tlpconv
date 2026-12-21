package tlpconv

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func parseTestdata(t *testing.T, name string) Profile {
	t.Helper()

	profile, err := ParseFile(filepath.Join("testdata", name))

	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}

	return profile
}

func TestParseFileReadsLogin(t *testing.T) {
	cases := map[string]Profile{
		"basic.tlp": {Alias: "basic", Host: "test.example.com", Port: 22, User: "prueba", Tunnels: []Tunnel{}},
		"port.tlp":  {Alias: "port", Host: "test.example.com", Port: 2222, User: "otro", Tunnels: []Tunnel{}},
	}

	for name, want := range cases {
		got := parseTestdata(t, name)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

func TestParseFileReadsTunnelsAndSocks(t *testing.T) {
	got := parseTestdata(t, "tunnels.tlp")

	want := Profile{
		Alias:     "tunnels",
		Host:      "test.example.com",
		Port:      22,
		User:      "prueba",
		SocksPort: 1080,
		Tunnels: []Tunnel{
			{Direction: DirectionLocal, ListenHost: "127.0.0.1", ListenPort: 8080, TargetHost: "localhost", TargetPort: 80},
			{Direction: DirectionRemote, ListenHost: "127.0.0.1", ListenPort: 9000, TargetHost: "localhost", TargetPort: 22},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseRejectsForeignData(t *testing.T) {
	_, err := Parse(bytes.NewReader([]byte("Host example\n")))

	if !errors.Is(err, ErrUnknownFormat) {
		t.Fatalf("got %v, want %v", err, ErrUnknownFormat)
	}
}

func FuzzParse(f *testing.F) {
	for _, name := range []string{"basic.tlp", "port.tlp", "tunnels.tlp"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))

		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parse(data)
	})
}
