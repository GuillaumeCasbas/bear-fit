package workout

import (
	"math"
	"time"

	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

func buildSession(s *mesgdef.Session, dev map[string]float64) Session {
	out := Session{
		Sport:     s.Sport.String(),
		StartTime: s.StartTime.UTC().Format(time.RFC3339),
	}

	elapsed, okE := scaledU32(s.TotalElapsedTime, 1000)
	timer, okT := scaledU32(s.TotalTimerTime, 1000)
	if okE {
		out.TotalElapsedTime = formatDuration(elapsed)
	}
	if okT {
		out.TotalTimerTime = formatDuration(timer)
	}
	if okE && okT && elapsed-timer >= 10 {
		out.PauseTime = formatDuration(elapsed - timer)
	}

	if d, ok := scaledU32(s.TotalDistance, 100); ok {
		out.TotalDistanceKm = ptr(round(d/1000, 2))
	}
	if v, ok := speed(s.EnhancedAvgSpeed, s.AvgSpeed); ok {
		out.AvgSpeedKmh = ptr(round(v*3.6, 2))
		out.AvgPace = formatPace(v)
	}
	if v, ok := speed(s.EnhancedMaxSpeed, s.MaxSpeed); ok {
		out.MaxSpeedKmh = ptr(round(v*3.6, 2))
		out.MaxPace = formatPace(v)
	}

	out.AvgHeartRate = u8(s.AvgHeartRate)
	out.MaxHeartRate = u8(s.MaxHeartRate)
	out.AvgCadence = cadence(s.AvgCadence)
	out.MaxCadence = cadence(s.MaxCadence)
	out.TotalAscent = u16(s.TotalAscent)
	out.TotalDescent = u16(s.TotalDescent)
	out.TotalCalories = u16(s.TotalCalories)
	if v, ok := scaledU16(s.TrainingStressScore, 10); ok {
		out.TrainingStressScore = ptr(round(v, 1))
	}
	out.AvgPower = u16(s.AvgPower)
	out.NormalizedPower = u16(s.NormalizedPower)

	if v, ok := dev["feeling"]; ok {
		out.Feeling = ptr(int(math.Round(v)))
	}
	if v, ok := dev["recovery_time"]; ok {
		out.RecoveryTimeH = ptr(round(v/3600, 1))
	}
	if v, ok := dev["estimated_vo2_max"]; ok {
		out.EstimatedVO2Max = ptr(round(v, 1))
	}
	return out
}

func buildLap(index int, l *mesgdef.Lap) Lap {
	out := Lap{Index: index}
	if !l.StartTime.IsZero() && !l.StartTime.Equal(time.Unix(0, 0)) {
		out.StartTime = l.StartTime.UTC().Format("15:04:05")
	}
	if t, ok := scaledU32(l.TotalTimerTime, 1000); ok {
		out.TotalTimerTime = formatDuration(t)
	}
	if d, ok := scaledU32(l.TotalDistance, 100); ok {
		out.TotalDistanceM = ptr(int(math.Round(d)))
	}
	if v, ok := speed(l.EnhancedAvgSpeed, l.AvgSpeed); ok {
		out.AvgSpeedKmh = ptr(round(v*3.6, 2))
		out.AvgPace = formatPace(v)
	}
	out.AvgHeartRate = u8(l.AvgHeartRate)
	out.MaxHeartRate = u8(l.MaxHeartRate)
	out.AvgCadence = cadence(l.AvgCadence)
	out.MaxCadence = cadence(l.MaxCadence)
	out.AvgPower = u16(l.AvgPower)
	out.MaxPower = u16(l.MaxPower)
	if l.LapTrigger != typedef.LapTriggerInvalid {
		out.LapTrigger = l.LapTrigger.String()
	}
	return out
}

// devFields resolves developer fields by name, using the file's field_description messages.
func devFields(descs []*mesgdef.FieldDescription, fields []proto.DeveloperField) map[string]float64 {
	names := map[[2]uint8]string{}
	for _, d := range descs {
		if len(d.FieldName) > 0 {
			names[[2]uint8{d.DeveloperDataIndex, d.FieldDefinitionNumber}] = d.FieldName[0]
		}
	}
	out := map[string]float64{}
	for _, f := range fields {
		name, ok := names[[2]uint8{f.DeveloperDataIndex, f.Num}]
		if !ok {
			continue
		}
		if v, ok := numeric(f.Value.Any()); ok {
			out[name] = v
		}
	}
	return out
}
