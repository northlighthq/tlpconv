package tlpconv

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	profileExtension  = ".tlp"
	signature         = "Tunnelier "
	headerFieldsSize  = 34
	afterPortSize     = 1
	afterSpnSize      = 2
	afterCompression  = 10
	c2sTrailerStrings = 1
	s2cTrailerStrings = 2
)

var compressionNames = map[string]struct{}{
	"none":             {},
	"zlib":             {},
	"zlib@openssh.com": {},
}

var ErrUnknownFormat = errors.New("tlpconv: unknown tlp format")

func ParseFile(path string) (Profile, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return Profile{}, fmt.Errorf("tlpconv: read: %w", err)
	}

	profile, err := parse(data)

	if err != nil {
		return Profile{}, err
	}
	profile.Alias = strings.TrimSuffix(filepath.Base(path), profileExtension)

	return profile, nil
}

func Parse(input io.Reader) (Profile, error) {
	data, err := io.ReadAll(input)

	if err != nil {
		return Profile{}, fmt.Errorf("tlpconv: read: %w", err)
	}

	return parse(data)
}

func parse(data []byte) (Profile, error) {
	source := &reader{data: data}

	version, err := source.string()

	if err != nil {
		return Profile{}, err
	}

	if !strings.HasPrefix(version, signature) {
		return Profile{}, fmt.Errorf("%w: missing signature", ErrUnknownFormat)
	}

	profile, err := parseLogin(source)

	if err != nil {
		return Profile{}, err
	}

	tunnelsStart, ok := findTunnels(data)

	if !ok {
		return Profile{}, fmt.Errorf("%w: tunnels not found", ErrUnknownFormat)
	}
	source.offset = tunnelsStart

	err = parseForwarding(source, &profile)

	if err != nil {
		return Profile{}, err
	}

	return profile, nil
}

func parseLogin(source *reader) (Profile, error) {
	err := source.skip(headerFieldsSize)

	if err != nil {
		return Profile{}, err
	}

	host, err := source.string()

	if err != nil {
		return Profile{}, err
	}

	port, err := source.uint32()

	if err != nil {
		return Profile{}, err
	}

	err = source.skip(afterPortSize)

	if err != nil {
		return Profile{}, err
	}

	_, err = source.strings(2)

	if err != nil {
		return Profile{}, err
	}

	err = source.skip(afterSpnSize)

	if err != nil {
		return Profile{}, err
	}

	user, err := source.string()

	if err != nil {
		return Profile{}, err
	}

	return Profile{Host: host, Port: port, User: user}, nil
}

func parseForwarding(source *reader, profile *Profile) error {
	local, err := parseTunnels(source, DirectionLocal, c2sTrailerStrings)

	if err != nil {
		return err
	}

	remote, err := parseTunnels(source, DirectionRemote, s2cTrailerStrings)

	if err != nil {
		return err
	}
	profile.Tunnels = append(local, remote...)

	socksEnabled, err := source.bool()

	if err != nil {
		return err
	}

	_, err = source.string()

	if err != nil {
		return err
	}

	socksPort, err := source.string()

	if err != nil {
		return err
	}

	if !socksEnabled {
		return nil
	}
	profile.SocksPort, err = parsePort(socksPort)

	return err
}

func parseTunnels(source *reader, direction Direction, trailerStrings int) ([]Tunnel, error) {
	err := source.skip(1)

	if err != nil {
		return nil, err
	}

	count, err := source.uint32()

	if err != nil {
		return nil, err
	}

	if count > len(source.data) {
		return nil, fmt.Errorf("%w: %d tunnels", ErrUnknownFormat, count)
	}

	tunnels := make([]Tunnel, 0, count)

	for range count {
		tunnel, enabled, err := parseTunnel(source, direction, trailerStrings)

		if err != nil {
			return nil, err
		}

		if enabled {
			tunnels = append(tunnels, tunnel)
		}
	}

	return tunnels, nil
}

func parseTunnel(source *reader, direction Direction, trailerStrings int) (Tunnel, bool, error) {
	enabled, err := source.bool()

	if err != nil {
		return Tunnel{}, false, err
	}

	fields, err := source.strings(4 + trailerStrings)

	if err != nil {
		return Tunnel{}, false, err
	}

	listenPort, err := parsePort(fields[1])

	if err != nil {
		return Tunnel{}, false, err
	}

	targetPort, err := parsePort(fields[3])

	if err != nil {
		return Tunnel{}, false, err
	}

	tunnel := Tunnel{
		Direction:  direction,
		ListenHost: fields[0],
		ListenPort: listenPort,
		TargetHost: fields[2],
		TargetPort: targetPort,
	}

	return tunnel, enabled, nil
}

func parsePort(value string) (int, error) {
	port, err := strconv.Atoi(value)

	if err != nil || port < 0 || port > 65535 {
		return 0, fmt.Errorf("%w: port %q", ErrUnknownFormat, value)
	}

	return port, nil
}

func findTunnels(data []byte) (int, bool) {
	found := -1

	for offset := 0; offset+uint32Size <= len(data); offset++ {
		size := int(binary.BigEndian.Uint32(data[offset:]))
		end := offset + uint32Size + size

		if size == 0 || end > len(data) {
			continue
		}

		if isCompressionList(data[offset+uint32Size : end]) {
			found = end + afterCompression
		}
	}

	if found < 0 || found > len(data) {
		return 0, false
	}

	return found, true
}

func isCompressionList(value []byte) bool {
	for name := range bytes.SplitSeq(value, []byte(",")) {
		if _, ok := compressionNames[string(name)]; !ok {
			return false
		}
	}

	return true
}
