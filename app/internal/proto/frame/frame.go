
package frame

type Frame struct {
	Version uint8
	Type    uint8
	Flags   uint16
	Payload []byte
}

const (
	TypeTelemetry uint8 = 1
	TypeACK       uint8 = 2
	TypeError     uint8 = 3
 	AllowedFlags uint16 = FlagCompressed
	FlagNone       uint16 = 0
	FlagCompressed uint16 = 1 << 0
    Magic           uint16 = 0x4E58
    Version         uint8  = 1
    HeaderSize             = 10
    MaxPayloadSize         = 1024 * 1024
)

func ValidType(t uint8) bool {
	switch t {
	case TypeTelemetry, TypeACK, TypeError:
		return true
	default:
		return false
	}
}

func ValidFlags(flags uint16) bool {
	return flags & ^AllowedFlags == 0
}