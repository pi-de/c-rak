package tlv

import (
	"encoding/binary"
	"errors"
)

func Encode(t TLV) ([]byte, error) {
	if uint64(len(t.Value)) > uint64(^uint32(0)) {
		return nil, errors.New("TLV value too large")
	}

	data := make([]byte, 6+len(t.Value))

	binary.BigEndian.PutUint16(data[0:2], t.Type)
	binary.BigEndian.PutUint32(data[2:6], uint32(len(t.Value)))

	copy(data[6:], t.Value)

	return data, nil
}

func EncodeMany(items []TLV) ([]byte, error) {
	var data []byte

	for _, item := range items {
		encoded, err := Encode(item)
		if err != nil {
			return nil, err
		}

		data = append(data, encoded...)
	}

	return data, nil
}

