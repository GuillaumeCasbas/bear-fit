# bear-fit

A small command-line tool that turns a running workout recorded by a Suunto watch (`.fit` file) into a readable summary: Markdown by default, or JSON.

It exports the session **as it was recorded**, with no smoothing, correction or interpretation. Deciding what the workout was supposed to be (intervals, recoveries, heart-rate artefacts) is left to whoever reads the export: you, or a coach.

Built and checked against a Suunto Race S recording.

## Install

Requires Go 1.27 or later.

Build into `bin/`:

```bash
go build -o bin/bear-fit ./cmd/bear-fit
```

Or install it into your `$GOBIN`:

```bash
go install ./cmd/bear-fit
```

## Project layout

```
cmd/bear-fit/       CLI entry point: flags, output file
internal/workout/   FIT decoding and extraction of the session and laps
internal/render/    JSON and Markdown output
data/               your .fit files (git-ignored)
```

## Usage

```bash
bear-fit [--format md|json] <file.fit>
```

- `--format`: `md` (default) or `json`. Flags must come before the file name.
- Output is written to `workout-YYYY-MM-DD.md` (or `.json`) in the current directory, dated from the session start (UTC). An existing file with the same name is overwritten.
- The command exits with a non-zero code and an error message if the file cannot be decoded, contains no session or several sessions (multisport), or is not a running activity.

## What is exported

### Session

| Key | Description |
|---|---|
| `sport` | FIT sport (`running`) |
| `start_time` | Start time, ISO 8601, UTC |
| `total_elapsed_time` | Elapsed time, including pauses |
| `total_timer_time` | Moving time |
| `pause_time` | Elapsed minus moving time, only when it is 10 s or more |
| `total_distance_km` | Distance in km |
| `avg_speed_kmh`, `avg_pace` | Average speed (km/h) and pace (min/km) |
| `max_speed_kmh`, `max_pace` | Maximum speed and pace |
| `avg_heart_rate`, `max_heart_rate` | Heart rate (bpm) |
| `avg_cadence`, `max_cadence` | Cadence in steps per minute |
| `total_ascent`, `total_descent` | Elevation gain and loss (m) |
| `total_calories` | kcal |
| `training_stress_score` | TSS as computed by Suunto |
| `avg_power`, `normalized_power` | Power (W), wrist-based or from a pod |
| `feeling` | Post-workout feeling, 1 to 5 (Suunto developer field) |
| `recovery_time_h` | Estimated recovery time in hours (Suunto developer field) |
| `estimated_vo2_max` | Estimated VO2max, ml/min/kg (Suunto developer field) |

### Laps

One entry per lap, in recording order: `index`, `start_time` (UTC), `total_timer_time`, `total_distance_m`, `avg_speed_kmh`, `avg_pace`, `avg_heart_rate`, `max_heart_rate`, `avg_cadence`, `max_cadence`, `avg_power`, `max_power`, `lap_trigger` (FIT value as is: `manual`, `distance`, `time`…).

### Conventions

- Numbers are JSON numbers. Durations (`h:mm:ss` or `mm:ss`) and paces (`m:ss`) are formatted strings.
- Paces are rounded to the second. Session distance and speeds keep 2 decimals; TSS, recovery time and VO2max keep 1.
- Suunto stores running cadence per foot; it is doubled to give total steps per minute.
- A field missing from the file, or holding a FIT invalid value, is left out of the export (the key in JSON, the row or column in Markdown).

## Examples

Markdown (default):

```markdown
# Workout on 2026-12-09

## Session

| Metric | Value |
|---|---|
| Start (UTC) | 2026-12-09 10:36:16 |
| Moving time | 1:27:31 |
| Distance | 14.35 km |
| Avg pace | 6:06/km (9.84 km/h) |
| HR avg / max | 156 / 194 bpm |
| TSS | 95.9 |

## Laps (51)

| # | Start | Time | Distance | Pace | km/h | HR avg | HR max | Cadence | Trigger |
|---|---|---|---|---|---|---|---|---|---|
| 1 | 10:36:16 | 20:00 | 2974 m | 6:44 | 8.92 | 144 | 163 | 162 | manual |
```

JSON (`--format json`):

```json
{
  "title": "Workout on 2026-12-09",
  "session": {
    "sport": "running",
    "start_time": "2026-12-09T10:36:16Z",
    "total_timer_time": "1:27:31",
    "total_distance_km": 14.35,
    "avg_pace": "6:06",
    "avg_heart_rate": 156,
    "avg_cadence": 164,
    "training_stress_score": 95.9
  },
  "laps": [
    {
      "index": 1,
      "start_time": "10:36:16",
      "total_timer_time": "20:00",
      "total_distance_m": 2974,
      "avg_pace": "6:44",
      "avg_heart_rate": 144,
      "lap_trigger": "manual"
    }
  ]
}
```

(Both shortened: the real output contains every available row, column and key.)

## Out of scope

Second-by-second records, GPS track, altitude, temperature, heart-rate and power zones, multisport, swimming and cycling.

## Privacy

Workout files are health data. The `data/` folder, `.fit` files and generated `workout-*` exports are git-ignored, and the project has no tests built on real recordings.

## Dependencies

[`github.com/muktihari/fit`](https://github.com/muktihari/fit) for decoding FIT files.
