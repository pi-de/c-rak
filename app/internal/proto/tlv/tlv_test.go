
package tlv

import (
	"bytes"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	original := TLV{
		Type:  1,
		Value: []byte{0, 0, 0, 100},
	}

	data, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if decoded.Type != original.Type {
		t.Fatal("type mismatch")
	}

	if !bytes.Equal(decoded.Value, original.Value) {
		t.Fatal("value mismatch")
	}
}

func TestEncodeDecodeMany(t *testing.T) {
	original := []TLV{
		{Type: 1, Value: []byte{0, 0, 0, 100}},
		{Type: 2, Value: []byte{0, 0, 0, 50}},
		{Type: 3, Value: []byte("device-01")},
	}

	data, err := EncodeMany(original)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := DecodeMany(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(decoded) != len(original) {
		t.Fatal("TLV count mismatch")
	}

	for i := range original {
		if decoded[i].Type != original[i].Type {
			t.Fatal("type mismatch")
		}

		if !bytes.Equal(decoded[i].Value, original[i].Value) {
			t.Fatal("value mismatch")
		}
	}
}

func TestInvalidLength(t *testing.T) {
	data := []byte{
		0x00, 0x01,
		0x00, 0x00, 0x00, 0x05,
		0x01, 0x02,
	}

	_, err := Decode(data)
	if err == nil {
		t.Fatal("expected invalid length error")
	}
}
