package render

import (
	"fmt"
	"strings"

	"bear-fit/internal/workout"
)

// Markdown renders the workout as a session table followed by a lap table.
func Markdown(w *workout.Workout) []byte {
	var b strings.Builder
	s := w.Session

	fmt.Fprintf(&b, "# %s\n\n## Session\n\n| Metric | Value |\n|---|---|\n", w.Title)
	row := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&b, "| %s | %s |\n", label, value)
		}
	}
	row("Start (UTC)", strings.Replace(strings.TrimSuffix(s.StartTime, "Z"), "T", " ", 1))
	row("Elapsed time", s.TotalElapsedTime)
	row("Moving time", s.TotalTimerTime)
	row("Paused time", s.PauseTime)
	row("Distance", unit(fmtF(s.TotalDistanceKm, 2), "km"))
	row("Avg pace", paceSpeed(s.AvgPace, s.AvgSpeedKmh))
	row("Max pace", paceSpeed(s.MaxPace, s.MaxSpeedKmh))
	row("HR avg / max", unit(pair(fmtI(s.AvgHeartRate), fmtI(s.MaxHeartRate)), "bpm"))
	row("Cadence avg / max", unit(pair(fmtI(s.AvgCadence), fmtI(s.MaxCadence)), "spm"))
	row("Ascent / descent", unit(pair(fmtI(s.TotalAscent), fmtI(s.TotalDescent)), "m"))
	row("Calories", unit(fmtI(s.TotalCalories), "kcal"))
	row("Power avg / NP", unit(pair(fmtI(s.AvgPower), fmtI(s.NormalizedPower)), "W"))
	row("TSS", fmtF(s.TrainingStressScore, 1))
	if s.Feeling != nil {
		row("Feeling", fmtI(s.Feeling)+"/5")
	}
	row("Recovery time", unit(fmtF(s.RecoveryTimeH, 1), "h"))
	row("Estimated VO2max", unit(fmtF(s.EstimatedVO2Max, 1), "ml/min/kg"))

	fmt.Fprintf(&b, "\n## Laps (%d)\n\n", len(w.Laps))
	if len(w.Laps) == 0 {
		return []byte(b.String())
	}

	type column struct {
		header string
		value  func(workout.Lap) string
	}
	all := []column{
		{"#", func(l workout.Lap) string { return fmt.Sprint(l.Index) }},
		{"Start", func(l workout.Lap) string { return l.StartTime }},
		{"Time", func(l workout.Lap) string { return l.TotalTimerTime }},
		{"Distance", func(l workout.Lap) string { return unit(fmtI(l.TotalDistanceM), "m") }},
		{"Pace", func(l workout.Lap) string { return l.AvgPace }},
		{"km/h", func(l workout.Lap) string { return fmtF(l.AvgSpeedKmh, 2) }},
		{"HR avg", func(l workout.Lap) string { return fmtI(l.AvgHeartRate) }},
		{"HR max", func(l workout.Lap) string { return fmtI(l.MaxHeartRate) }},
		{"Cadence", func(l workout.Lap) string { return fmtI(l.AvgCadence) }},
		{"Cad. max", func(l workout.Lap) string { return fmtI(l.MaxCadence) }},
		{"Power", func(l workout.Lap) string { return fmtI(l.AvgPower) }},
		{"Power max", func(l workout.Lap) string { return fmtI(l.MaxPower) }},
		{"Trigger", func(l workout.Lap) string { return l.LapTrigger }},
	}
	// Keep only the columns with at least one value.
	var cols []column
	for _, c := range all {
		for _, l := range w.Laps {
			if c.value(l) != "" {
				cols = append(cols, c)
				break
			}
		}
	}

	headers := make([]string, len(cols))
	seps := make([]string, len(cols))
	for i, c := range cols {
		headers[i], seps[i] = c.header, "---"
	}
	fmt.Fprintf(&b, "| %s |\n|%s|\n", strings.Join(headers, " | "), strings.Join(seps, "|"))
	for _, l := range w.Laps {
		cells := make([]string, len(cols))
		for i, c := range cols {
			cells[i] = c.value(l)
		}
		fmt.Fprintf(&b, "| %s |\n", strings.Join(cells, " | "))
	}
	return []byte(b.String())
}

func fmtI(v *int) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(*v)
}

func fmtF(v *float64, decimals int) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%.*f", decimals, *v)
}

// pair renders "a / b", or the single available value.
func pair(a, b string) string {
	switch {
	case a != "" && b != "":
		return a + " / " + b
	case a != "":
		return a + " / -"
	case b != "":
		return "- / " + b
	}
	return ""
}

func unit(v, u string) string {
	if v == "" {
		return ""
	}
	return v + " " + u
}

func paceSpeed(pace string, kmh *float64) string {
	if pace == "" {
		return ""
	}
	return fmt.Sprintf("%s/km (%s km/h)", pace, fmtF(kmh, 2))
}
