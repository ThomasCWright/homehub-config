package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

const (
	dbPath                = "/home/thomaswright/homehub-config/dialysis/dialysis.db"
	defaultDurationSecond = 3*3600 + 15*60
)

type Status struct {
	Status                   string `json:"status"`
	Hours                    int    `json:"hours"`
	Minutes                  int    `json:"minutes"`
	TotalSeconds             int    `json:"total_seconds"`
	StartedAt                string `json:"started_at"`
	PausedAt                 string `json:"paused_at"`
	AccumulatedPausedSeconds int    `json:"accumulated_paused_seconds"`
	RemainingSeconds         int    `json:"remaining_seconds"`
	ElapsedSeconds           int    `json:"elapsed_seconds"`
	HalfTimeRemainingSeconds int    `json:"half_time_remaining_seconds"`
	EndWarningActive         bool   `json:"end_warning_active"`
	NextEvent                string `json:"next_event"`
	NextEventMinutes         int    `json:"next_event_minutes"`
	NextEventTime            string `json:"next_event_time"`
	FinishTime               string `json:"finish_time"`
}

type StartRequest struct {
	Hours   int `json:"hours"`
	Minutes int `json:"minutes"`
}

var (
	db         *sql.DB
	londonZone *time.Location
)

func init() {
	var err error
	londonZone, err = time.LoadLocation("Europe/London")
	if err != nil {
		londonZone = time.UTC
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("mkdir: %v", err)
	}
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("open: %v", err)
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;"); err != nil {
		log.Fatalf("pragma: %v", err)
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS dialysis (id INTEGER PRIMARY KEY AUTOINCREMENT, status TEXT NOT NULL, total_seconds INTEGER NOT NULL, started_at TEXT NOT NULL, paused_at TEXT NOT NULL, accumulated_paused_seconds INTEGER NOT NULL);")
	if err != nil {
		log.Fatalf("create table: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM dialysis").Scan(&count); err != nil {
		log.Fatalf("count: %v", err)
	}
	if count == 0 {
		_, err = db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "idle", defaultDurationSecond, "", "", 0)
		if err != nil {
			log.Fatalf("seed: %v", err)
		}
	}
}

func main() {
	http.HandleFunc("/dialysis/api/status", statusHandler)
	http.HandleFunc("/dialysis/api/start", startHandler)
	http.HandleFunc("/dialysis/api/pause", pauseHandler)
	http.HandleFunc("/dialysis/api/resume", resumeHandler)
	http.HandleFunc("/dialysis/api/reset", resetHandler)
	log.Println("Starting server on localhost:8100")
	log.Fatal(http.ListenAndServe("127.0.0.1:8100", nil))
}

func computeCurrentStatus() (Status, error) {
	var s Status
	row := db.QueryRow("SELECT status, total_seconds, started_at, paused_at, accumulated_paused_seconds FROM dialysis ORDER BY id DESC LIMIT 1")
	if err := row.Scan(&s.Status, &s.TotalSeconds, &s.StartedAt, &s.PausedAt, &s.AccumulatedPausedSeconds); err != nil {
		return s, err
	}
	s.Hours = s.TotalSeconds / 3600
	s.Minutes = (s.TotalSeconds % 3600) / 60
	now := time.Now()

	switch s.Status {
	case "running":
		startedAt, err := time.Parse(time.RFC3339, s.StartedAt)
		if err != nil {
			startedAt = now
		}
		elapsed := int(now.Sub(startedAt).Seconds()) - s.AccumulatedPausedSeconds
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed >= s.TotalSeconds {
			s.Status = "finished"
			s.ElapsedSeconds = s.TotalSeconds
			s.RemainingSeconds = 0
			s.HalfTimeRemainingSeconds = 0
			s.NextEvent = "Finished"
			s.NextEventTime = now.In(londonZone).Format("15:04")
			s.FinishTime = s.NextEventTime
			_, _ = db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "finished", s.TotalSeconds, s.StartedAt, "", s.AccumulatedPausedSeconds)
			return s, nil
		}
		s.ElapsedSeconds = elapsed
		s.RemainingSeconds = s.TotalSeconds - elapsed
		fillEvents(&s, now)
	case "paused":
		startedAt, _ := time.Parse(time.RFC3339, s.StartedAt)
		pausedAt, _ := time.Parse(time.RFC3339, s.PausedAt)
		elapsed := int(pausedAt.Sub(startedAt).Seconds()) - s.AccumulatedPausedSeconds
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed > s.TotalSeconds {
			elapsed = s.TotalSeconds
		}
		s.ElapsedSeconds = elapsed
		s.RemainingSeconds = s.TotalSeconds - elapsed
		fillEvents(&s, now)
	case "finished":
		s.ElapsedSeconds = s.TotalSeconds
		s.NextEvent = "Finished"
		s.NextEventTime = now.In(londonZone).Format("15:04")
		s.FinishTime = s.NextEventTime
	default:
		s.Status = "idle"
		s.RemainingSeconds = s.TotalSeconds
		// No next events when idle - show "Ready to start" instead
		s.NextEvent = "Timer Ready"
		s.NextEventMinutes = 0
		s.NextEventTime = ""
		s.FinishTime = ""
		s.HalfTimeRemainingSeconds = 0
	}
	return s, nil
}

// FR-005: Next Event threshold is TTT/2 = 5850 seconds (97.5 minutes)
const (
	ttt                    = 11700              // Total Treatment Time in seconds (3h 15m)
	halfTimeThreshold      = ttt / 2            // Half Time threshold: 5850s (97.5 min)
	endWarningThreshold    = 900                // End Warning at ≤900s remaining (FR-006: 15 minutes)
)

func fillEvents(s *Status, now time.Time) {
	// FR-005: Next Event determination based on RTT vs TTT/2 threshold (97.5 min = 5850s)
	if s.TotalSeconds <= halfTimeThreshold {
		// If RTT (remaining treatment time entered by user) is less than TTT/2, next event is "Finish"
		s.HalfTimeRemainingSeconds = 0
		s.NextEvent = "Finish"
		s.NextEventMinutes = int(math.Ceil(float64(s.RemainingSeconds) / 60.0))
		s.NextEventTime = now.Add(time.Duration(s.RemainingSeconds) * time.Second).In(londonZone).Format("15:04")
	} else {
		// If RTT is greater than TTT/2, next event is "Half Time" - calculate time until threshold
		timeToHalfTime := halfTimeThreshold - s.ElapsedSeconds
		if timeToHalfTime <= 0 {
			// Half time already passed (edge case)
			s.HalfTimeRemainingSeconds = 0
			s.NextEvent = "Finish"
			s.NextEventMinutes = int(math.Ceil(float64(s.RemainingSeconds) / 60.0))
			s.NextEventTime = now.Add(time.Duration(s.RemainingSeconds) * time.Second).In(londonZone).Format("15:04")
		} else {
			s.HalfTimeRemainingSeconds = timeToHalfTime
			s.NextEvent = "Half Time"
			s.NextEventMinutes = int(math.Ceil(float64(s.HalfTimeRemainingSeconds) / 60.0))
			s.NextEventTime = now.Add(time.Duration(s.HalfTimeRemainingSeconds) * time.Second).In(londonZone).Format("15:04")
		}
	}
	// FR-006: End Warning active when remaining seconds ≤ 900 (15 minutes) but > 0
	s.EndWarningActive = s.RemainingSeconds <= endWarningThreshold && s.RemainingSeconds > 0
	s.FinishTime = now.Add(time.Duration(s.RemainingSeconds) * time.Second).In(londonZone).Format("15:04")
}

func writeStatusJSON(w http.ResponseWriter) {
	s, err := computeCurrentStatus()
	if err != nil {
		http.Error(w, "Failed to query status", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s)
}

func statusHandler(w http.ResponseWriter, r *http.Request) { writeStatusJSON(w) }

func startHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	totalSeconds := defaultDurationSecond
	var req StartRequest
	if r.Body != nil && json.NewDecoder(r.Body).Decode(&req) == nil && (req.Hours > 0 || req.Minutes > 0) {
		totalSeconds = req.Hours*3600 + req.Minutes*60
	}
	if hStr := r.URL.Query().Get("hours"); hStr != "" {
		h, _ := strconv.Atoi(hStr)
		m, _ := strconv.Atoi(r.URL.Query().Get("minutes"))
		if h > 0 || m > 0 {
			totalSeconds = h*3600 + m*60
		}
	}
	_, err := db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "running", totalSeconds, time.Now().Format(time.RFC3339), "", 0)
	if err != nil {
		http.Error(w, "Failed to start", http.StatusInternalServerError)
		return
	}
	writeStatusJSON(w)
}

func pauseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := computeCurrentStatus()
	if err == nil && s.Status == "running" {
		_, _ = db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "paused", s.TotalSeconds, s.StartedAt, time.Now().Format(time.RFC3339), s.AccumulatedPausedSeconds)
	}
	writeStatusJSON(w)
}

func resumeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s, err := computeCurrentStatus()
	if err == nil && s.Status == "paused" {
		pausedAt, perr := time.Parse(time.RFC3339, s.PausedAt)
		extra := 0
		if perr == nil && time.Now().After(pausedAt) {
			extra = int(time.Now().Sub(pausedAt).Seconds())
		}
		_, _ = db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "running", s.TotalSeconds, s.StartedAt, "", s.AccumulatedPausedSeconds+extra)
	}
	writeStatusJSON(w)
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, _ = db.Exec("INSERT INTO dialysis (status, total_seconds, started_at, paused_at, accumulated_paused_seconds) VALUES (?, ?, ?, ?, ?)", "idle", defaultDurationSecond, "", "", 0)
	writeStatusJSON(w)
}