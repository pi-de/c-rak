
package frame

import (
	"encoding/binary"
	"errors"
)

func Decode(data []byte) (*Frame, error) {
	if len(data) < HeaderSize {
		return nil, errors.New("incomplete frame header")
	}

	if binary.BigEndian.Uint16(data[0:2]) != Magic {
		return nil, errors.New("invalid frame magic")
	}

	version := data[2]
	if version != Version {
		return nil, errors.New("unsupported frame version")
	}

	if !ValidType(data[3]) {
		return nil, errors.New("invalid frame type")
	}

	flags := binary.BigEndian.Uint16(data[4:6])
	if !ValidFlags(flags) {
		return nil, errors.New("invalid frame flags")
	}

	payloadSize := binary.BigEndian.Uint32(data[6:10])

	if payloadSize > MaxPayloadSize {
		return nil, errors.New("payload too large")
	}

	if uint64(len(data)) != uint64(HeaderSize)+uint64(payloadSize) {
		return nil, errors.New("invalid payload length")
	}

	f := &Frame{
		Version: version,
		Type:    data[3],
		Flags:   flags,
		Payload: make([]byte, int(payloadSize)),
	}

	copy(f.Payload, data[HeaderSize:])

	return f, nil
}
