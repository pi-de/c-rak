package frame

import (
	"errors"
	"nex/internal/proto/tlv"
)

func NewTelemetry(items []tlv.TLV) (*Frame, error) {
	payload, err := tlv.EncodeMany(items)
	if err != nil {
		return nil, err
	}

	return &Frame{
		Version: Version,
		Type:    TypeTelemetry,
		Flags:   FlagNone,
		Payload: payload,
	}, nil
}



func DecodeTelemetry(f *Frame) ([]tlv.TLV, error) {
	if f.Type != TypeTelemetry {
		return nil, errors.New("invalid telemetry frame")
	}

	return tlv.DecodeMany(f.Payload)
}
