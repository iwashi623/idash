package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

// statusCodes は本物のポータルの Status フィルタ(?status=0〜4)との対応。API の都合なのでここに置く。
var statusCodes = map[string]string{
	"0": StatusPending, "1": StatusRunning, "2": StatusErrored, "3": StatusCancelled, "4": StatusFinished,
}

// Server は JSON の読み書きと静的配信だけを担う。
type Server struct {
	portal *Portal
	mux    *http.ServeMux
}

func NewServer(portal *Portal, web fs.FS) *Server {
	s := &Server{portal: portal, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /api/config", s.handleConfig)
	s.mux.HandleFunc("GET /api/jobs", s.handleList)
	s.mux.HandleFunc("POST /api/jobs", s.handleEnqueue)
	s.mux.HandleFunc("GET /api/jobs/{id}", s.handleGet)
	s.mux.HandleFunc("POST /api/jobs/{id}/cancel", s.handleCancel)
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeErr(w, 404, "not found") })
	s.mux.Handle("/", staticHandler(web))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	c := s.portal.cfg
	writeJSON(w, 200, map[string]any{
		"contest": c.Contest, "title": c.Title, "targets": c.Targets, "bench_ip": c.BenchIP,
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if v, ok := statusCodes[status]; ok {
		status = v
	}
	writeJSON(w, 200, map[string]any{"jobs": s.portal.List(status)})
}

func (s *Server) handleEnqueue(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetIndex int    `json:"target_index"`
		EnqueuedBy  string `json:"enqueued_by"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	job, err := s.portal.Enqueue(req.TargetIndex, strings.TrimSpace(req.EnqueuedBy))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"job": job})
}

func jobID(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id"))
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := jobID(r)
	if err != nil {
		writeErr(w, 400, "id が不正です")
		return
	}
	job, stdout, err := s.portal.Get(id)
	if errors.Is(err, errNotFound) {
		writeErr(w, 404, "ジョブがありません")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	resp := map[string]any{"job": job}
	if r.URL.Query().Get("stdout") != "0" {
		resp["stdout"] = stdout
	}
	writeJSON(w, 200, resp)
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	id, err := jobID(r)
	if err != nil {
		writeErr(w, 400, "id が不正です")
		return
	}
	if err := s.portal.Cancel(id); err != nil {
		if errors.Is(err, errNotFound) {
			writeErr(w, 404, "ジョブがありません")
			return
		}
		writeErr(w, 409, err.Error())
		return
	}
	job, _, err := s.portal.Get(id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"job": job})
}
