package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type Recorder struct {
	mu        sync.Mutex
	active    int
	completed int
	events    int64
	duration  time.Duration
}

type Stats struct {
	Active            int     `json:"active"`
	Completed         int     `json:"completed"`
	Events            int64   `json:"events"`
	AverageDurationMS float64 `json:"average_duration_ms"`
}

func NewRecorder() *Recorder {
	return &Recorder{}
}

func (r *Recorder) Begin() time.Time {
	r.mu.Lock()
	r.active++
	r.mu.Unlock()
	return time.Now()
}

func (r *Recorder) End(start time.Time, events int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active > 0 {
		r.active--
	}
	r.completed++
	r.events += int64(events)
	r.duration += time.Since(start)
}

func (r *Recorder) Snapshot() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	stats := Stats{
		Active:    r.active,
		Completed: r.completed,
		Events:    r.events,
	}
	if r.completed > 0 {
		stats.AverageDurationMS = float64(r.duration.Milliseconds()) / float64(r.completed)
	}
	return stats
}

func (r *Recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(r.Snapshot()); err != nil {
		http.Error(w, "encode stats", http.StatusInternalServerError)
	}
}
