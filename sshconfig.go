package tlpconv

import (
	"fmt"
	"strings"
)

const defaultPort = 22

func Format(profiles []Profile) string {
	var builder strings.Builder

	for index, profile := range profiles {
		if index > 0 {
			builder.WriteString("\n")
		}
		writeProfile(&builder, profile)
	}

	return builder.String()
}

func writeProfile(builder *strings.Builder, profile Profile) {
	fmt.Fprintf(builder, "Host %s\n", alias(profile))
	writeOption(builder, "HostName", profile.Host)
	writeOption(builder, "User", profile.User)

	if profile.Port != 0 && profile.Port != defaultPort {
		fmt.Fprintf(builder, "    Port %d\n", profile.Port)
	}

	for _, tunnel := range profile.Tunnels {
		writeTunnel(builder, tunnel)
	}

	if profile.SocksPort != 0 {
		fmt.Fprintf(builder, "    DynamicForward %d\n", profile.SocksPort)
	}
}

func writeTunnel(builder *strings.Builder, tunnel Tunnel) {
	keyword := "LocalForward"

	if tunnel.Direction == DirectionRemote {
		keyword = "RemoteForward"
	}

	fmt.Fprintf(builder, "    %s %s %s\n", keyword, endpoint(tunnel.ListenHost, tunnel.ListenPort), endpoint(tunnel.TargetHost, tunnel.TargetPort))
}

func writeOption(builder *strings.Builder, key, value string) {
	if value == "" {
		return
	}
	fmt.Fprintf(builder, "    %s %s\n", key, quote(value))
}

func endpoint(host string, port int) string {
	if host == "" {
		return fmt.Sprint(port)
	}

	if strings.Contains(host, ":") {
		return fmt.Sprintf("[%s]:%d", host, port)
	}

	return fmt.Sprintf("%s:%d", host, port)
}

func alias(profile Profile) string {
	name := strings.Join(strings.Fields(profile.Alias), "-")

	if name == "" {
		return profile.Host
	}

	return name
}

func quote(value string) string {
	if !strings.ContainsAny(value, " \t") {
		return value
	}

	return `"` + value + `"`
}
