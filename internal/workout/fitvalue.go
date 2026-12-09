package workout

import (
	"math"

	"github.com/muktihari/fit/profile/basetype"
)

// numeric converts a scalar developer field value to float64, rejecting FIT invalid values.
func numeric(v any) (float64, bool) {
	switch x := v.(type) {
	case uint8:
		return float64(x), x != basetype.Uint8Invalid
	case int8:
		return float64(x), x != basetype.Sint8Invalid
	case uint16:
		return float64(x), x != basetype.Uint16Invalid
	case int16:
		return float64(x), x != basetype.Sint16Invalid
	case uint32:
		return float64(x), x != basetype.Uint32Invalid
	case int32:
		return float64(x), x != basetype.Sint32Invalid
	case uint64:
		return float64(x), x != basetype.Uint64Invalid
	case int64:
		return float64(x), x != basetype.Sint64Invalid
	case float32:
		return float64(x), math.Float32bits(x) != basetype.Float32Invalid && !math.IsNaN(float64(x))
	case float64:
		return x, math.Float64bits(x) != basetype.Float64Invalid && !math.IsNaN(x)
	}
	return 0, false
}

// speed returns a speed in m/s, preferring the 32-bit enhanced field.
func speed(enhanced uint32, legacy uint16) (float64, bool) {
	if v, ok := scaledU32(enhanced, 1000); ok && v > 0 {
		return v, true
	}
	if v, ok := scaledU16(legacy, 1000); ok && v > 0 {
		return v, true
	}
	return 0, false
}

// cadence converts Suunto's per-foot cadence (rpm) to total steps per minute.
func cadence(v uint8) *int {
	if v == basetype.Uint8Invalid {
		return nil
	}
	return ptr(int(v) * 2)
}

func u8(v uint8) *int {
	if v == basetype.Uint8Invalid {
		return nil
	}
	return ptr(int(v))
}

func u16(v uint16) *int {
	if v == basetype.Uint16Invalid {
		return nil
	}
	return ptr(int(v))
}

func scaledU16(v uint16, scale float64) (float64, bool) {
	if v == basetype.Uint16Invalid {
		return 0, false
	}
	return float64(v) / scale, true
}

func scaledU32(v uint32, scale float64) (float64, bool) {
	if v == basetype.Uint32Invalid {
		return 0, false
	}
	return float64(v) / scale, true
}

func ptr[T any](v T) *T { return &v }

func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}
