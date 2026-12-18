
package frame

import (
	"encoding/binary"
	"errors"
	"io"
)

func Read(r io.Reader) (*Frame, error) {
	header := make([]byte, HeaderSize)

	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}

	if binary.BigEndian.Uint16(header[0:2]) != Magic {
		return nil, errors.New("invalid frame magic")
	}

	version := header[2]
	if version != Version {
		return nil, errors.New("unsupported frame version")
	}

	if !ValidType(header[3]) {
		return nil, errors.New("invalid frame type")
	}

	flags := binary.BigEndian.Uint16(header[4:6])
	if !ValidFlags(flags) {
		return nil, errors.New("invalid frame flags")
	}

	payloadSize := binary.BigEndian.Uint32(header[6:10])
	if payloadSize > MaxPayloadSize {
		return nil, errors.New("payload too large")
	}

	payload := make([]byte, int(payloadSize))

	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}

	return &Frame{
		Version: version,
		Type:    header[3],
		Flags:   flags,
		Payload: payload,
	}, nil
}
