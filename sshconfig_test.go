package tlpconv

import "testing"

func TestFormatWritesHostWithTunnelsAndSocks(t *testing.T) {
	profiles := []Profile{{
		Alias:     "my server",
		Host:      "test.example.com",
		Port:      2222,
		User:      "prueba",
		SocksPort: 1080,
		Tunnels: []Tunnel{
			{Direction: DirectionLocal, ListenHost: "127.0.0.1", ListenPort: 8080, TargetHost: "localhost", TargetPort: 80},
			{Direction: DirectionRemote, ListenPort: 9000, TargetHost: "::1", TargetPort: 22},
		},
	}}

	want := "Host my-server\n" +
		"    HostName test.example.com\n" +
		"    User prueba\n" +
		"    Port 2222\n" +
		"    LocalForward 127.0.0.1:8080 localhost:80\n" +
		"    RemoteForward 9000 [::1]:22\n" +
		"    DynamicForward 1080\n"

	got := Format(profiles)

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatOmitsDefaultPortAndFallsBackToHost(t *testing.T) {
	profiles := []Profile{{Host: "test.example.com", Port: defaultPort}}

	want := "Host test.example.com\n    HostName test.example.com\n"

	got := Format(profiles)

	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
