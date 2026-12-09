package workout

import (
	"fmt"
	"math"
)

// formatDuration renders seconds as mm:ss, or h:mm:ss from one hour.
func formatDuration(seconds float64) string {
	s := int(math.Round(seconds))
	h, m, sec := s/3600, s%3600/60, s%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}

// formatPace renders a speed in m/s as a pace in m:ss per km, rounded to the second.
func formatPace(mps float64) string {
	s := int(math.Round(1000 / mps))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
