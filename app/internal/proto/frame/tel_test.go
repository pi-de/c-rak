
package frame

import (
	"testing"

	"nex/internal/proto/tlv"
)

func TestNewTelemetry(t *testing.T) {
	items := []tlv.TLV{
		{
			Type:  1,
			Value: []byte{0, 0, 0, 100},
		},
		{
			Type:  2,
			Value: []byte("device-01"),
		},
	}

	f, err := NewTelemetry(items)
	if err != nil {
		t.Fatal(err)
	}

	if f.Type != TypeTelemetry {
		t.Fatal("invalid frame type")
	}

	if f.Version != Version {
		t.Fatal("invalid frame version")
	}
}

func TestDecodeTelemetry(t *testing.T) {
	items := []tlv.TLV{
		{
			Type:  1,
			Value: []byte{0, 0, 0, 100},
		},
		{
			Type:  2,
			Value: []byte("device-01"),
		},
	}

	f, err := NewTelemetry(items)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := DecodeTelemetry(f)
	if err != nil {
		t.Fatal(err)
	}

	if len(decoded) != len(items) {
		t.Fatal("TLV count mismatch")
	}

	for i := range items {
		if decoded[i].Type != items[i].Type {
			t.Fatal("TLV type mismatch")
		}
	}
}

func TestDecodeInvalidTelemetry(t *testing.T) {
	f := &Frame{
		Type:    TypeACK,
		Payload: []byte("test"),
	}

	_, err := DecodeTelemetry(f)
	if err == nil {
		t.Fatal("expected invalid telemetry frame error")
	}
}
