
package frame

import (
	"bytes"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	original := Frame{
		Type:    TypeTelemetry,
		Payload: []byte("Hello NEX"),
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

	if !bytes.Equal(decoded.Payload, original.Payload) {
		t.Fatal("payload mismatch")
	}
}

func TestInvalidType(t *testing.T) {
	f := Frame{
		Type:    99,
		Payload: []byte("test"),
	}

	_, err := Encode(f)
	if err == nil {
		t.Fatal("expected invalid type error")
	}
}

func TestInvalidFlags(t *testing.T) {
	f := Frame{
		Type:  TypeTelemetry,
		Flags: 0xFFFF,
	}

	_, err := Encode(f)
	if err == nil {
		t.Fatal("expected invalid flags error")
	}
}

func TestMaxPayloadSize(t *testing.T) {
	f := Frame{
		Type:    TypeTelemetry,
		Payload: make([]byte, MaxPayloadSize+1),
	}

	_, err := Encode(f)
	if err == nil {
		t.Fatal("expected payload too large error")
	}
}

func TestRead(t *testing.T) {
	original := Frame{
		Type:    TypeTelemetry,
		Payload: []byte("Hello NEX"),
	}

	data, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(decoded.Payload, original.Payload) {
		t.Fatal("payload mismatch")
	}
}
