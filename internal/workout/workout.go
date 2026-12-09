// Package workout extracts a running session and its laps from a FIT file.
package workout

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/typedef"
)

// Workout is the export of one running session, as recorded by the watch.
type Workout struct {
	Title   string  `json:"title"`
	Session Session `json:"session"`
	Laps    []Lap   `json:"laps"`

	// Date is the session start date (UTC), formatted YYYY-MM-DD.
	Date string `json:"-"`
}

// Session summarizes the whole workout.
type Session struct {
	Sport               string   `json:"sport"`
	StartTime           string   `json:"start_time"`
	TotalElapsedTime    string   `json:"total_elapsed_time,omitempty"`
	TotalTimerTime      string   `json:"total_timer_time,omitempty"`
	PauseTime           string   `json:"pause_time,omitempty"`
	TotalDistanceKm     *float64 `json:"total_distance_km,omitempty"`
	AvgSpeedKmh         *float64 `json:"avg_speed_kmh,omitempty"`
	AvgPace             string   `json:"avg_pace,omitempty"`
	MaxSpeedKmh         *float64 `json:"max_speed_kmh,omitempty"`
	MaxPace             string   `json:"max_pace,omitempty"`
	AvgHeartRate        *int     `json:"avg_heart_rate,omitempty"`
	MaxHeartRate        *int     `json:"max_heart_rate,omitempty"`
	AvgCadence          *int     `json:"avg_cadence,omitempty"`
	MaxCadence          *int     `json:"max_cadence,omitempty"`
	TotalAscent         *int     `json:"total_ascent,omitempty"`
	TotalDescent        *int     `json:"total_descent,omitempty"`
	TotalCalories       *int     `json:"total_calories,omitempty"`
	TrainingStressScore *float64 `json:"training_stress_score,omitempty"`
	AvgPower            *int     `json:"avg_power,omitempty"`
	NormalizedPower     *int     `json:"normalized_power,omitempty"`
	Feeling             *int     `json:"feeling,omitempty"`
	RecoveryTimeH       *float64 `json:"recovery_time_h,omitempty"`
	EstimatedVO2Max     *float64 `json:"estimated_vo2_max,omitempty"`
}

// Lap is one press of the lap button (or one auto lap).
type Lap struct {
	Index          int      `json:"index"`
	StartTime      string   `json:"start_time,omitempty"`
	TotalTimerTime string   `json:"total_timer_time,omitempty"`
	TotalDistanceM *int     `json:"total_distance_m,omitempty"`
	AvgSpeedKmh    *float64 `json:"avg_speed_kmh,omitempty"`
	AvgPace        string   `json:"avg_pace,omitempty"`
	AvgHeartRate   *int     `json:"avg_heart_rate,omitempty"`
	MaxHeartRate   *int     `json:"max_heart_rate,omitempty"`
	AvgCadence     *int     `json:"avg_cadence,omitempty"`
	MaxCadence     *int     `json:"max_cadence,omitempty"`
	AvgPower       *int     `json:"avg_power,omitempty"`
	MaxPower       *int     `json:"max_power,omitempty"`
	LapTrigger     string   `json:"lap_trigger,omitempty"`
}

// Read decodes a FIT activity file and extracts its running session and laps.
func Read(r io.Reader) (*Workout, error) {
	dec := decoder.New(r)
	fit, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("cannot read FIT file: %w", err)
	}
	act := filedef.NewActivity(fit.Messages...)

	switch len(act.Sessions) {
	case 0:
		return nil, errors.New("no session in file")
	case 1:
	default:
		return nil, fmt.Errorf("%d sessions in file: multisport is not supported", len(act.Sessions))
	}
	s := act.Sessions[0]
	if s.Sport != typedef.SportRunning {
		return nil, fmt.Errorf("unsupported sport %q: only running is supported", s.Sport)
	}
	if s.StartTime.IsZero() || s.StartTime.Equal(time.Unix(0, 0)) {
		return nil, errors.New("session has no start time")
	}

	start := s.StartTime.UTC()
	w := &Workout{
		Date:    start.Format("2006-01-02"),
		Session: buildSession(s, devFields(act.FieldDescriptions, s.DeveloperFields)),
	}
	w.Title = "Workout on " + w.Date
	w.Laps = make([]Lap, 0, len(act.Laps))
	for i, l := range act.Laps {
		w.Laps = append(w.Laps, buildLap(i+1, l))
	}
	return w, nil
}
