package tlv

import (
	"encoding/binary"
	"errors"
)

func Decode(data []byte) (*TLV, error) {
	if len(data) < 6 {
		return nil, errors.New("incomplete TLV header")
	}

	t := binary.BigEndian.Uint16(data[0:2])
	length := binary.BigEndian.Uint32(data[2:6])

	if uint64(len(data)) != 6+uint64(length) {
		return nil, errors.New("invalid TLV length")
	}

	value := make([]byte, int(length))
	copy(value, data[6:])

	return &TLV{
		Type:  t,
		Value: value,
	}, nil
}


func DecodeMany(data []byte) ([]TLV, error) {
	var items []TLV

	for len(data) > 0 {
		if len(data) < 6 {
			return nil, errors.New("incomplete TLV header")
		}

		length := binary.BigEndian.Uint32(data[2:6])

		if uint64(len(data)) < 6+uint64(length) {
			return nil, errors.New("incomplete TLV value")
		}

		size := 6 + int(length)

		item, err := Decode(data[:size])
		if err != nil {
			return nil, err
		}

		items = append(items, *item)
		data = data[size:]
	}

	return items, nil
}
