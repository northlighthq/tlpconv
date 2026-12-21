package tlpconv

import (
	"encoding/binary"
	"fmt"
)

const (
	uint32Size    = 4
	maxStringSize = 1 << 16
)

type reader struct {
	data   []byte
	offset int
}

func (r *reader) skip(size int) error {
	if size < 0 || r.offset+size > len(r.data) {
		return fmt.Errorf("%w: truncated at %d", ErrUnknownFormat, r.offset)
	}
	r.offset += size

	return nil
}

func (r *reader) byte() (byte, error) {
	start := r.offset

	err := r.skip(1)

	if err != nil {
		return 0, err
	}

	return r.data[start], nil
}

func (r *reader) bool() (bool, error) {
	value, err := r.byte()

	return value != 0, err
}

func (r *reader) uint32() (int, error) {
	start := r.offset

	err := r.skip(uint32Size)

	if err != nil {
		return 0, err
	}

	return int(binary.BigEndian.Uint32(r.data[start:r.offset])), nil
}

func (r *reader) string() (string, error) {
	size, err := r.uint32()

	if err != nil {
		return "", err
	}

	if size > maxStringSize {
		return "", fmt.Errorf("%w: string of %d bytes at %d", ErrUnknownFormat, size, r.offset)
	}

	start := r.offset

	err = r.skip(size)

	if err != nil {
		return "", err
	}

	return string(r.data[start:r.offset]), nil
}

func (r *reader) strings(count int) ([]string, error) {
	values := make([]string, 0, count)

	for range count {
		value, err := r.string()

		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}

	return values, nil
}
