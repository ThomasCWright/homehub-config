package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Config struct {
	VikunjaURL   string
	VikunjaToken string
	LocalURL     string
	FastModel    string
	SynthModel   string
	WinURL       string
	WinModel     string
	BacklogName  string
	ReadyName    string
	RepoDir      string
	DBPath       string
}

type ChatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Session struct {
	TaskID    int
	Title     string
	ProjectID int
	ViewID    int
	Messages  []ChatMsg
}

var (
	cfg     Config
	db      *sql.DB
	httpCli = &http.Client{Timeout: 180 * time.Second}
	parkRe  = regexp.MustCompile(`(?i)\b(park|parked|create\s+(?:a\s+)?new\s+idea|spin\s*off)\b`)
	fenceRe = regexp.MustCompile("(?i)^```(?:json)?\\s*|\\s*```$")
)

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func loadConfig() Config {
	repo := envOr("REPO_DIR", "/home/thomaswright/homehub-config")
	return Config{
		VikunjaURL:   strings.TrimRight(os.Getenv("VIKUNJA_URL"), "/"),
		VikunjaToken: os.Getenv("VIKUNJA_TOKEN"),
		LocalURL:     envOr("OLLAMA_LOCAL_URL", "http://localhost:11434/api/chat"),
		FastModel:    envOr("OLLAMA_FAST_MODEL", "qwen2.5:3b"),
		SynthModel:   envOr("OLLAMA_LOCAL_MODEL", "qwen2.5:7b"),
		WinURL:       envOr("OLLAMA_WIN_URL", "http://win-desktop:11434/api/chat"),
		WinModel:     envOr("OLLAMA_WIN_MODEL", "qwen2.5:14b"),
		BacklogName:  strings.ToLower(envOr("BUCKET_BACKLOG_NAME", "Backlog")),
		ReadyName:    strings.ToLower(envOr("BUCKET_READY_NAME", "Ready")),
		RepoDir:      repo,
		DBPath:       filepath.Join(repo, "refiner", "sessions.db"),
	}
}

func initDB() error {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return err
	}
	var err error
	db, err = sql.Open("sqlite", "file:"+cfg.DBPath+"?_pragma=journal_mode(WAL)&_busy_timeout=5000")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		task_id INTEGER PRIMARY KEY,
		title TEXT NOT NULL,
		project_id INTEGER NOT NULL,
		view_id INTEGER DEFAULT 0,
		messages_json TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func readSnippet(rel string) string {
	b, err := os.ReadFile(filepath.Join(cfg.RepoDir, rel))
	if err != nil {
		return ""
	}
	if len(b) > 4000 {
		b = b[:4000]
	}
	return string(b)
}

func buildSystemPrompt() string {
	return fmt.Sprintf(
		"Lead Architect for Fedora HomeHub (192.168.0.119). Native systemd, Caddy :80, SQLite/Vikunja, OliveTin, Piper TTS, elderly-friendly UI.\n\n"+
			"=== ARCHITECTURE ===\n%s\n\n=== VISION ===\n%s\n\n"+
			"RULES:\n1. Never re-ask answered questions.\n2. Never invent user answers.\n"+
			"3. Start each reply with 2-4 'Confirmed so far:' bullets.\n"+
			"4. Parked ideas are already saved; stay on the active task.\n"+
			"5. Ask 2-3 new focused questions.\n"+
			"6. When clear, say: 'We have everything needed—click Approve & Push to Ready whenever you're satisfied, or add any final tweaks.'",
		readSnippet("docs/ARCHITECTURE.md"), readSnippet("docs/VISION.md"),
	)
}

func vikunjaReq(ctx context.Context, method, path string, payload any, out any) error {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, cfg.VikunjaURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.VikunjaToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("vikunja %s %s: HTTP %d: %s", method, path, resp.StatusCode, string(raw))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func findKanban(ctx context.Context, pid int) (viewID, backlogID, readyID int, err error) {
	var views []map[string]any
	if err = vikunjaReq(ctx, "GET", fmt.Sprintf("/projects/%d/views", pid), nil, &views); err != nil {
		return
	}
	for _, v := range views {
		if v["view_kind"] == "kanban" {
			viewID = int(v["id"].(float64))
			if def, ok := v["default_bucket_id"].(float64); ok {
				backlogID = int(def)
			}
			break
		}
	}
	if viewID == 0 {
		return
	}
	var buckets []map[string]any
	if err = vikunjaReq(ctx, "GET", fmt.Sprintf("/projects/%d/views/%d/buckets", pid, viewID), nil, &buckets); err != nil {
		return
	}
	for _, b := range buckets {
		name := strings.ToLower(strings.TrimSpace(fmt.Sprint(b["title"])))
		id := int(b["id"].(float64))
		if name == cfg.BacklogName {
			backlogID = id
		} else if name == cfg.ReadyName {
			readyID = id
		}
	}
	return
}

func ollamaRun(ctx context.Context, msgs []ChatMsg, tier string, synth bool, onToken func(string)) (string, error) {
	url, model, ctxLen := cfg.LocalURL, cfg.FastModel, 4096
	if tier == "win" {
		url, model, ctxLen = cfg.WinURL, cfg.WinModel, 8192
	} else if synth {
		model, ctxLen = cfg.SynthModel, 8192
	}
	payload := map[string]any{
		"model":    model,
		"messages": msgs,
		"stream":   onToken != nil,
		"options":  map[string]any{"temperature": 0.2, "num_ctx": ctxLen, "repeat_penalty": 1.15},
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpCli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama HTTP %d: %s", resp.StatusCode, string(raw))
	}
	if onToken == nil {
		var res struct {
			Message ChatMsg `json:"message"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			return "", err
		}
		return strings.TrimSpace(res.Message.Content), nil
	}
	var full strings.Builder
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var chunk struct {
			Message ChatMsg `json:"message"`
			Done    bool    `json:"done"`
		}
		if json.Unmarshal(sc.Bytes(), &chunk) == nil && chunk.Message.Content != "" {
			full.WriteString(chunk.Message.Content)
			onToken(chunk.Message.Content)
		}
	}
	return strings.TrimSpace(full.String()), sc.Err()
}

func saveSession(s Session) error {
	b, _ := json.Marshal(s.Messages)
	_, err := db.Exec(`INSERT INTO sessions (task_id, title, project_id, view_id, messages_json, updated_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(task_id) DO UPDATE SET
			view_id = excluded.view_id,
			messages_json = excluded.messages_json,
			updated_at = CURRENT_TIMESTAMP`,
		s.TaskID, s.Title, s.ProjectID, s.ViewID, string(b))
	return err
}

func getSession(taskID int) (*Session, error) {
	var s Session
	var raw string
	err := db.QueryRow(`SELECT task_id, title, project_id, view_id, messages_json FROM sessions WHERE task_id = ?`, taskID).
		Scan(&s.TaskID, &s.Title, &s.ProjectID, &s.ViewID, &raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(raw), &s.Messages)
	return &s, nil
}

func visibleMessages(msgs []ChatMsg) []ChatMsg {
	out := make([]ChatMsg, 0, len(msgs))
	for _, m := range msgs {
		if m.Role != "system" {
			out = append(out, m)
		}
	}
	return out
}

func createParkedIdea(ctx context.Context, pid int, title, notes string, parentID int) (int, error) {
	viewID, backlogID, _, err := findKanban(ctx, pid)
	if err != nil {
		return 0, err
	}
	desc := strings.TrimSpace(notes)
	if parentID > 0 {
		note := fmt.Sprintf("Spun off from task #%d during refinement (parked for later).", parentID)
		if desc != "" {
			desc += "\n\n" + note
		} else {
			desc = note
		}
	}
	payload := map[string]any{"title": strings.TrimSpace(title), "description": desc}
	if backlogID > 0 {
		payload["bucket_id"] = backlogID
	}
	var created map[string]any
	if err := vikunjaReq(ctx, "PUT", fmt.Sprintf("/projects/%d/tasks", pid), payload, &created); err != nil {
		return 0, err
	}
	newID := int(created["id"].(float64))
	if newID > 0 && viewID > 0 && backlogID > 0 {
		_ = vikunjaReq(ctx, "POST", fmt.Sprintf("/projects/%d/views/%d/buckets/%d/tasks", pid, viewID, backlogID),
			map[string]any{"task_id": newID}, nil)
	}
	return newID, nil
}

func extractAndPark(ctx context.Context, text string, pid, parentID int, tier string) []map[string]any {
	if !parkRe.MatchString(text) {
		return nil
	}
	msgs := []ChatMsg{
		{Role: "system", Content: `Extract ONLY new spin-off ideas explicitly requested to create or park. Output valid JSON: [{"title":"...","notes":"..."}] or []. No markdown.`},
		{Role: "user", Content: text},
	}
	raw, err := ollamaRun(ctx, msgs, tier, false, nil)
	if err != nil {
		return nil
	}
	raw = fenceRe.ReplaceAllString(strings.TrimSpace(raw), "")
	var items []struct {
		Title string `json:"title"`
		Notes string `json:"notes"`
	}
	if json.Unmarshal([]byte(raw), &items) != nil {
		return nil
	}
	var out []map[string]any
	for _, it := range items {
		t := strings.TrimSpace(it.Title)
		if t == "" {
			continue
		}
		id, err := createParkedIdea(ctx, pid, t, it.Notes, parentID)
		if err != nil {
			out = append(out, map[string]any{"id": "ERROR", "title": fmt.Sprintf("%s (%v)", t, err)})
		} else {
			out = append(out, map[string]any{"id": id, "title": t})
		}
	}
	return out
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handleBacklog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var projects []map[string]any
	if err := vikunjaReq(r.Context(), "GET", "/projects", nil, &projects); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var projList []map[string]any
	var tasks []map[string]any
	for _, p := range projects {
		pid := int(p["id"].(float64))
		if pid < 0 {
			continue
		}
		ptitle := fmt.Sprint(p["title"])
		projList = append(projList, map[string]any{"id": pid, "title": ptitle})
		viewID, backlogID, _, err := findKanban(r.Context(), pid)
		if err != nil || viewID == 0 || backlogID == 0 {
			continue
		}
		var entries []map[string]any
		if err := vikunjaReq(r.Context(), "GET", fmt.Sprintf("/projects/%d/views/%d/tasks", pid, viewID), nil, &entries); err != nil {
			continue
		}
		for _, e := range entries {
			var cands []any
			if rawTasks, ok := e["tasks"].([]any); ok && int(e["id"].(float64)) == backlogID {
				cands = rawTasks
			} else if bid, ok := e["bucket_id"].(float64); ok && int(bid) == backlogID {
				cands = []any{e}
			}
			for _, c := range cands {
				t, ok := c.(map[string]any)
				if !ok || t["done"] == true {
					continue
				}
				desc := strings.TrimSpace(fmt.Sprint(t["description"]))
				if t["description"] == nil {
					desc = ""
				}
				if !strings.Contains(desc, "## Goal") {
					tasks = append(tasks, map[string]any{
						"id": int(t["id"].(float64)), "title": t["title"],
						"project_id": pid, "project_title": ptitle,
						"view_id": viewID, "description": desc,
					})
				}
			}
		}
	}
	writeJSON(w, 200, map[string]any{"tasks": tasks, "projects": projList})
}

func handleCreateIdea(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title     string `json:"title"`
		Notes     string `json:"notes"`
		ProjectID int    `json:"project_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if strings.TrimSpace(body.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "Title is required"})
		return
	}
	pid := body.ProjectID
	if pid == 0 {
		var projects []map[string]any
		_ = vikunjaReq(r.Context(), "GET", "/projects", nil, &projects)
		for _, p := range projects {
			if id := int(p["id"].(float64)); id > 0 {
				pid = id
				break
			}
		}
	}
	id, err := createParkedIdea(r.Context(), pid, body.Title, body.Notes, 0)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "title": strings.TrimSpace(body.Title), "project_id": pid})
}

func handleSessionStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TaskID int    `json:"task_id"`
		Tier   string `json:"tier"`
		Reset  bool   `json:"reset"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if !body.Reset {
		if ex, err := getSession(body.TaskID); err == nil && ex != nil {
			writeJSON(w, 200, map[string]any{"task_id": ex.TaskID, "title": ex.Title, "messages": visibleMsgs(ex.Messages)})
			return
		}
	}
	var task map[string]any
	if err := vikunjaReq(r.Context(), "GET", fmt.Sprintf("/tasks/%d", body.TaskID), nil, &task); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	title := fmt.Sprint(task["title"])
	pid := int(task["project_id"].(float64))
	viewID, _, _, _ := findKanban(r.Context(), pid)
	notes := ""
	if task["description"] != nil {
		notes = strings.TrimSpace(fmt.Sprint(task["description"]))
	}
	seed := fmt.Sprintf("I want to refine Backlog idea #%d: %q. Ask me 3 initial focused questions to get started.", body.TaskID, title)
	if notes != "" {
		seed += "\nInitial notes: " + notes
	}
	msgs := []ChatMsg{
		{Role: "system", Content: buildSystemPrompt()},
		{Role: "user", Content: seed},
	}
	reply, err := ollamaRun(r.Context(), msgs, body.Tier, false, nil)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	msgs = append(msgs, ChatMsg{Role: "assistant", Content: reply})
	_ = saveSession(Session{TaskID: body.TaskID, Title: title, ProjectID: pid, ViewID: viewID, Messages: msgs})
	writeJSON(w, 200, map[string]any{"task_id": body.TaskID, "title": title, "messages": visibleMsgs(msgs)})
}

func runTurn(ctx context.Context, taskID int, userText, tier string, onToken func(string)) (*Session, []map[string]any, error) {
	sess, err := getSession(taskID)
	if err != nil || sess == nil {
		return nil, nil, fmt.Errorf("session not found; call /start first")
	}
	parked := extractAndPark(ctx, userText, sess.ProjectID, taskID, tier)
	sess.Messages[0].Content = buildSystemPrompt()
	aug := userText
	if len(parked) > 0 {
		var parts []string
		for _, p := range parked {
			parts = append(parts, fmt.Sprintf("#%v '%v'", p["id"], p["title"]))
		}
		aug += "\n\n[System Note: Backend created parked Backlog cards: " + strings.Join(parts, ", ") + "]"
	}
	msgs := append(append([]ChatMsg{}, sess.Messages...), ChatMsg{Role: "user", Content: aug})
	reply, err := ollamaRun(ctx, msgs, tier, false, onToken)
	if err != nil {
		return nil, nil, err
	}
	if len(parked) > 0 {
		var badges []string
		for _, p := range parked {
			badges = append(badges, fmt.Sprintf("📌 Parked in Vikunja Backlog: #%v — %v", p["id"], p["title"]))
		}
		reply = strings.Join(badges, "\n") + "\n\n" + reply
	}
	sess.Messages = append(sess.Messages, ChatMsg{Role: "user", Content: userText}, ChatMsg{Role: "assistant", Content: reply})
	_ = saveSession(*sess)
	return sess, parked, nil
}

func handleSessionChat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TaskID  int    `json:"task_id"`
		Message string `json:"message"`
		Tier    string `json:"tier"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	sess, parked, err := runTurn(r.Context(), body.TaskID, strings.TrimSpace(body.Message), body.Tier, nil)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"task_id": body.TaskID, "messages": visibleMsgs(sess.Messages), "parked": parked})
}

func handleSessionStream(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TaskID  int    `json:"task_id"`
		Message string `json:"message"`
		Tier    string `json:"tier"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, 500, map[string]string{"error": "streaming unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	sendSSE := func(event string, data any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(b))
		flusher.Flush()
	}
	sess, parked, err := runTurn(r.Context(), body.TaskID, strings.TrimSpace(body.Message), body.Tier, func(tok string) {
		sendSSE("token", map[string]string{"token": tok})
	})
	if err != nil {
		sendSSE("error", map[string]string{"error": err.Error()})
		return
	}
	sendSSE("done", map[string]any{"task_id": body.TaskID, "messages": visibleMsgs(sess.Messages), "parked": parked})
}

func handleSessionFinalize(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TaskID int    `json:"task_id"`
		Tier   string `json:"tier"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	sess, err := getSession(body.TaskID)
	if err != nil || sess == nil {
		writeJSON(w, 404, map[string]string{"error": "Session not found"})
		return
	}
	prompt := "Synthesize ONLY what Thomas confirmed in this conversation into a clean Markdown Build Specification with these exact headings:\n" +
		"## Goal\n## User Interaction & Accessibility\n## Architecture & Components (Fedora systemd / Caddy / SQLite / Voice)\n## Implementation Steps\n## Acceptance Criteria\n\nOutput ONLY the Markdown specification."
	msgs := append(append([]ChatMsg{}, sess.Messages...), ChatMsg{Role: "user", Content: prompt})
	spec, err := ollamaRun(r.Context(), msgs, body.Tier, true, nil)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	viewID, _, readyID, _ := findKanban(r.Context(), sess.ProjectID)
	if err := vikunjaReq(r.Context(), "POST", fmt.Sprintf("/tasks/%d", body.TaskID), map[string]any{"description": spec}, nil); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	moved := false
	if viewID > 0 && readyID > 0 {
		if vikunjaReq(r.Context(), "POST", fmt.Sprintf("/projects/%d/views/%d/buckets/%d/tasks", sess.ProjectID, viewID, readyID), map[string]any{"task_id": body.TaskID}, nil) == nil {
			moved = true
		}
	}
	_ = vikunjaReq(r.Context(), "PUT", fmt.Sprintf("/tasks/%d/comments", body.TaskID), map[string]any{"comment": "Interactive refinement completed via HomeHub Refiner. Card moved to **Ready**."}, nil)
	writeJSON(w, 200, map[string]any{"task_id": body.TaskID, "moved_to_ready": moved, "spec": spec})
}

func main() {
	cfg = loadConfig()
	if err := initDB(); err != nil {
		log.Fatalf("initDB: %v", err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/refine/api/backlog", handleBacklog)
	mux.HandleFunc("/refine/api/ideas/create", handleCreateIdea)
	mux.HandleFunc("/refine/api/session/start", handleSessionStart)
	mux.HandleFunc("/refine/api/session/chat", handleSessionChat)
	mux.HandleFunc("/refine/api/session/stream", handleSessionStream)
	mux.HandleFunc("/refine/api/session/finalize", handleSessionFinalize)
	log.Println("HomeHub Interactive Refiner (Go) listening on localhost:8099")
	log.Fatal(http.ListenAndServe("127.0.0.1:8099", mux))
}

func visibleMsgs(msgs []ChatMsg) []ChatMsg {
	out := make([]ChatMsg, 0, len(msgs))
	for _, m := range msgs {
		if m.Role != "system" {
			out = append(out, m)
		}
	}
	return out
}
