
package frame

import (
	"encoding/binary"
	"errors"
)

func Encode(f Frame) ([]byte, error) {
	if f.Version == 0 {
		f.Version = Version
	}

	if f.Version != Version {
		return nil, errors.New("unsupported frame version")
	}

	if !ValidType(f.Type) {
		return nil, errors.New("invalid frame type")
	}

	if !ValidFlags(f.Flags) {
		return nil, errors.New("invalid frame flags")
	}

	if len(f.Payload) > MaxPayloadSize {
		return nil, errors.New("payload too large")
	}

	data := make([]byte, HeaderSize+len(f.Payload))

	binary.BigEndian.PutUint16(data[0:2], Magic)
	data[2] = f.Version
	data[3] = f.Type
	binary.BigEndian.PutUint16(data[4:6], f.Flags)
	binary.BigEndian.PutUint32(data[6:10], uint32(len(f.Payload)))

	copy(data[HeaderSize:], f.Payload)

	return data, nil
}
