// Package render writes a workout as JSON or Markdown.
package render

import (
	"encoding/json"

	"bear-fit/internal/workout"
)

// JSON renders the workout as indented JSON.
func JSON(w *workout.Workout) ([]byte, error) {
	b, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
