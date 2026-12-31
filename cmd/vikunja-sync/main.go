package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const defaultEnvPath = "/etc/homehub/refiner.env"

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

type Project struct {

	ID              int    `json:"id"`
	Title           string `json:"title"`
	ParentProjectID int    `json:"parent_project_id"`
}

type View struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	ViewKind string `json:"view_kind"`
}

type Bucket struct {
	ID    int         `json:"id"`
	Title string      `json:"title"`
	Tasks []TaskBrief `json:"tasks"`
}

type TaskBrief struct {
	ID          int    `json:"id"`
	Index       int    `json:"index"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
	ProjectID   int    `json:"project_id"`
}

type RelatedTask struct {
	ID        int    `json:"id"`
	Index     int    `json:"index"`
	ProjectID int    `json:"project_id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
}

func loadEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		k := strings.TrimSpace(parts[0])
		v := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func newClient() (*Client, error) {
	loadEnv(defaultEnvPath)
	baseURL := strings.TrimRight(os.Getenv("VIKUNJA_URL"), "/")
	token := os.Getenv("VIKUNJA_TOKEN")
	if baseURL == "" || token == "" {
		return nil, fmt.Errorf("VIKUNJA_URL or VIKUNJA_TOKEN missing in %s or env", defaultEnvPath)
	}
	return &Client{
		BaseURL: baseURL,
		Token:   token,
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}, nil
}

func (c *Client) do(method, path string, payload any, out any) error {
	var bodyBytes []byte
	if payload != nil {
		var err error
		bodyBytes, err = json.Marshal(payload)
		if err != nil {
			return err
		}
	}
	url := c.BaseURL + path
	for attempt := 0; attempt < 4; attempt++ {
		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequest(method, url, bodyReader)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out != nil && len(raw) > 0 {
				return json.Unmarshal(raw, out)
			}
			return nil
		}
		detail := string(raw)
		if resp.StatusCode == 500 && strings.Contains(detail, "database is locked") && attempt < 3 {
			time.Sleep(time.Duration(350*(attempt+1)) * time.Millisecond)
			continue
		}
		return fmt.Errorf("Vikunja %s %s -> HTTP %d: %s", method, path, resp.StatusCode, detail)
	}
	return fmt.Errorf("Vikunja %s %s -> failed after retries", method, path)
}

func (c *Client) getKanbanBuckets(projectID int) (int, []Bucket, error) {
	var views []View
	if err := c.do("GET", fmt.Sprintf("/projects/%d/views", projectID), nil, &views); err != nil {
		return 0, nil, err
	}
	var viewID int
	for _, v := range views {
		if v.ViewKind == "kanban" {
			viewID = v.ID
			break
		}
	}
	if viewID == 0 {
		return 0, nil, fmt.Errorf("no kanban view for project %d", projectID)
	}
	var buckets []Bucket
	if err := c.do("GET", fmt.Sprintf("/projects/%d/views/%d/tasks", projectID, viewID), nil, &buckets); err != nil {
		return viewID, nil, err
	}
	return viewID, buckets, nil
}

// resolveTask accepts "inbox#8", "meta#3", or plain "8" (global ID) and returns (globalTaskID, projectTitle, bucketTitle).
func (c *Client) resolveTask(ref string) (int, string, string, error) {
	ref = strings.Trim(strings.TrimSpace(ref), "[]\"'")
	if strings.Contains(ref, "#") && !strings.HasPrefix(ref, "#") {
		parts := strings.SplitN(ref, "#", 2)
		projQuery := strings.ToLower(strings.TrimSpace(parts[0]))
		idx, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return 0, "", "", fmt.Errorf("invalid task index in %q", ref)
		}
		var projects []Project
		if err := c.do("GET", "/projects", nil, &projects); err != nil {
			return 0, "", "", err
		}
		for _, p := range projects {
			if p.ID <= 0 || !strings.Contains(strings.ToLower(p.Title), projQuery) {
				continue
			}
			_, buckets, err := c.getKanbanBuckets(p.ID)
			if err != nil {
				continue
			}
			for _, b := range buckets {
				for _, t := range b.Tasks {
					if t.Index == idx {
						return t.ID, p.Title, b.Title, nil
					}
				}
			}
		}
		return 0, "", "", fmt.Errorf("task %q not found", ref)
	}

	globalID, err := strconv.Atoi(strings.TrimPrefix(ref, "#"))
	if err != nil {
		return 0, "", "", fmt.Errorf("invalid task reference %q", ref)
	}
	var task TaskBrief
	if err := c.do("GET", fmt.Sprintf("/tasks/%d", globalID), nil, &task); err != nil {
		return 0, "", "", err
	}
	var proj Project
	_ = c.do("GET", fmt.Sprintf("/projects/%d", task.ProjectID), nil, &proj)
	bucketName := "Unknown"
	if _, buckets, err := c.getKanbanBuckets(task.ProjectID); err == nil {
		for _, b := range buckets {
			for _, t := range b.Tasks {
				if t.ID == globalID {
					bucketName = b.Title
					break
				}
			}
		}
	}
	return globalID, proj.Title, bucketName, nil
}

func gitOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func cmdCommit(c *Client) error {
	commitMsg, err := gitOutput("log", "-1", "--pretty=%B")
	if err != nil {
		return err
	}
	// Matches [#8], [done #8], [inbox#8], [done inbox#8], [verify meta#3]
	re := regexp.MustCompile(`(?i)\[(?:(done|verify)\s+)?([a-z0-9_-]*#\d+)\]`)
	matches := re.FindAllStringSubmatch(commitMsg, -1)
	if len(matches) == 0 {
		return nil
	}

	shortHash, _ := gitOutput("log", "-1", "--pretty=%h")
	fullHash, _ := gitOutput("log", "-1", "--pretty=%H")
	subject, _ := gitOutput("log", "-1", "--pretty=%s")
	filesRaw, _ := gitOutput("diff-tree", "--no-commit-id", "--name-only", "-r", fullHash)

	var fileLines []string
	for _, f := range strings.Split(filesRaw, "\n") {
		if strings.TrimSpace(f) != "" {
			fileLines = append(fileLines, fmt.Sprintf("- `%s`", f))
		}
	}
	filesMD := "- *(no file changes)*"
	if len(fileLines) > 0 {
		filesMD = strings.Join(fileLines, "\n")
	}

	tasks := make(map[int]bool)
	labels := make(map[int]string)
	hasGlobalDone := strings.Contains(strings.ToLower(commitMsg), "[done")
	for _, m := range matches {
		ref := m[2]
		globalID, _, _, err := c.resolveTask(ref)
		if err != nil {
			fmt.Printf("[vikunja-sync] Warning: could not resolve %s: %v\n", ref, err)
			continue
		}
		isDone := strings.EqualFold(m[1], "done") || hasGlobalDone
		tasks[globalID] = tasks[globalID] || isDone
		labels[globalID] = ref
	}

	for taskID, forceDone := range tasks {
		var rawTask map[string]any
		if err := c.do("GET", fmt.Sprintf("/tasks/%d", taskID), nil, &rawTask); err != nil {
			fmt.Printf("[vikunja-sync] Warning: failed to fetch #%d: %v\n", taskID, err)
			continue
		}
		pid := int(rawTask["project_id"].(float64))
		viewID, buckets, err := c.getKanbanBuckets(pid)
		if err != nil {
			continue
		}

		var doneID, verifyID int
		for _, b := range buckets {
			t := strings.ToLower(strings.TrimSpace(b.Title))
			if strings.Contains(t, "done") || strings.Contains(t, "complete") {
				doneID = b.ID
			}
			if strings.Contains(t, "verify") {
				verifyID = b.ID
			}
		}

		targetID := verifyID
		isDoneBucket := false
		if forceDone || verifyID == 0 {
			targetID = doneID
			isDoneBucket = true
		}

		stageLabel := "Verify & Document"
		if isDoneBucket {
			stageLabel = "Done"
		}

		comment := fmt.Sprintf("**Git Commit `%s`** — %s\n\n**Changed files:**\n%s\n\nCard moved to **%s**.", shortHash, subject, filesMD, stageLabel)
		_ = c.do("PUT", fmt.Sprintf("/tasks/%d/comments", taskID), map[string]string{"comment": comment}, nil)

		if isDoneBucket {
			rawTask["done"] = true
			_ = c.do("POST", fmt.Sprintf("/tasks/%d", taskID), rawTask, nil)
		}
		if viewID != 0 && targetID != 0 {
			_ = c.do("POST", fmt.Sprintf("/projects/%d/views/%d/buckets/%d/tasks", pid, viewID, targetID), map[string]int{"task_id": taskID}, nil)
		}
		fmt.Printf("[vikunja-sync] Updated %s (id:%d) -> %s (commit %s)\n", labels[taskID], taskID, stageLabel, shortHash)
	}
	return nil
}

func cmdPull(c *Client, ref string) error {
	globalID, projTitle, bucketName, err := c.resolveTask(ref)
	if err != nil {
		return err
	}
	var task struct {
		TaskBrief
		RelatedTasks map[string][]RelatedTask `json:"related_tasks"`
	}
	if err := c.do("GET", fmt.Sprintf("/tasks/%d", globalID), nil, &task); err != nil {
		return err
	}

	projMap := make(map[int]string)
	var projects []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	if err := c.do("GET", "/projects", nil, &projects); err == nil {
		for _, p := range projects {
			projMap[p.ID] = p.Title
		}
	}

	var related []map[string]any
	for kind, items := range task.RelatedTasks {
		for _, rt := range items {
			pName := projMap[rt.ProjectID]
			if pName == "" {
				pName = fmt.Sprintf("proj%d", rt.ProjectID)
			}
			related = append(related, map[string]any{
				"kind":      kind,
				"ref":       fmt.Sprintf("%s#%d", pName, rt.Index),
				"global_id": rt.ID,
				"title":     rt.Title,
				"done":      rt.Done,
			})
		}
	}

	// Walk upward through parenttask / related links until no earlier parent exists
	visited := map[int]bool{task.ID: true}
	curRelated := task.RelatedTasks
	var lineage []map[string]any

	for {
		var next *RelatedTask
		// Prefer explicit "parenttask" first, then oldest/done "related" link
		for _, kind := range []string{"parenttask", "related"} {
			for i := range curRelated[kind] {
				cand := &curRelated[kind][i]
				if !visited[cand.ID] && (kind == "parenttask" || cand.Done || cand.Index < task.Index) {
					next = cand
					break
				}
			}
			if next != nil {
				break
			}
		}
		if next == nil {
			break
		}
		visited[next.ID] = true
		pName := projMap[next.ProjectID]
		if pName == "" {
			pName = fmt.Sprintf("proj%d", next.ProjectID)
		}
		lineage = append(lineage, map[string]any{
			"ref":       fmt.Sprintf("%s#%d", pName, next.Index),
			"global_id": next.ID,
			"title":     next.Title,
			"done":      next.Done,
		})
		// Fetch next hop's related_tasks
		var parentTask struct {
			RelatedTasks map[string][]RelatedTask `json:"related_tasks"`
		}
		if err := c.do("GET", fmt.Sprintf("/tasks/%d", next.ID), nil, &parentTask); err != nil {
			break
		}
		curRelated = parentTask.RelatedTasks
	}


	out := map[string]any{
		"ref":           fmt.Sprintf("%s#%d", projTitle, task.Index),
		"global_id":     task.ID,
		"index":         task.Index,
		"title":         task.Title,
		"description":   task.Description,
		"done":          task.Done,
		"project":       projTitle,
		"bucket":        bucketName,
		"related_tasks": related,
		"lineage": 		 lineage,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func cmdPush(c *Client, ref, bucketKeyword, comment string) error {
	globalID, projTitle, _, err := c.resolveTask(ref)
	if err != nil {
		return err
	}
	var rawTask map[string]any
	if err := c.do("GET", fmt.Sprintf("/tasks/%d", globalID), nil, &rawTask); err != nil {
		return err
	}
	pid := int(rawTask["project_id"].(float64))
	viewID, buckets, err := c.getKanbanBuckets(pid)
	if err != nil {
		return err
	}

	kw := strings.ToLower(strings.TrimSpace(bucketKeyword))
	var target *Bucket
	for i := range buckets {
		if strings.Contains(strings.ToLower(buckets[i].Title), kw) {
			target = &buckets[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("no bucket matching %q in %s", bucketKeyword, projTitle)
	}

	if err := c.do("POST", fmt.Sprintf("/projects/%d/views/%d/buckets/%d/tasks", pid, viewID, target.ID), map[string]int{"task_id": globalID}, nil); err != nil {
		return err
	}

	if strings.Contains(kw, "done") {
		rawTask["done"] = true
		_ = c.do("POST", fmt.Sprintf("/tasks/%d", globalID), rawTask, nil)
	}
	if strings.TrimSpace(comment) != "" {
		_ = c.do("PUT", fmt.Sprintf("/tasks/%d/comments", globalID), map[string]string{"comment": comment}, nil)
	}
	fmt.Printf("[vikunja-sync] Moved %s (id:%d) -> %s\n", ref, globalID, target.Title)
	return nil
}

func cmdBoard(c *Client) error {
	var projects []Project
	if err := c.do("GET", "/projects", nil, &projects); err != nil {
		return err
	}
	for _, p := range projects {
		if p.ID <= 0 {
			continue
		}
		_, buckets, err := c.getKanbanBuckets(p.ID)
		if err != nil {
			continue
		}
		for _, b := range buckets {
			bt := strings.ToLower(b.Title)
			if strings.Contains(bt, "ready") || strings.Contains(bt, "progress") || strings.Contains(bt, "verify") {
				for _, t := range b.Tasks {
					if !t.Done {
						fmt.Printf("%-26s [%-17s] %s\n", fmt.Sprintf("%s#%d", p.Title, t.Index), b.Title, t.Title)
					}
				}
			}
		}
	}
	return nil
}

func cmdList(c *Client, projectQuery, bucketQuery string) error {
	var projects []Project
	if err := c.do("GET", "/projects", nil, &projects); err != nil {
		return err
	}

	pq := strings.ToLower(strings.TrimSpace(projectQuery))
	bq := strings.ToLower(strings.TrimSpace(bucketQuery))

	var matched []Project
	for _, p := range projects {
		if p.ID <= 0 {
			continue
		}
		if pq == "" || strings.Contains(strings.ToLower(p.Title), pq) || strconv.Itoa(p.ID) == pq {
			matched = append(matched, p)
		}
	}
	if len(matched) == 0 {
		return fmt.Errorf("no project matching %q", projectQuery)
	}

	count := 0
	for _, p := range matched {
		_, buckets, err := c.getKanbanBuckets(p.ID)
		if err != nil {
			continue
		}
		for _, b := range buckets {
			bt := strings.ToLower(b.Title)
			if bq != "" && !strings.Contains(bt, bq) {
				continue
			}
			for _, t := range b.Tasks {
				if bq == "" && t.Done {
					continue
				}
				fmt.Printf("%-26s [%-17s] %s\n", fmt.Sprintf("%s#%d", p.Title, t.Index), b.Title, t.Title)
				count++
			}
		}
	}
	if count == 0 {
		fmt.Printf("No tasks found in %q\n", projectQuery)
	}
	return nil
}

func cmdCreate(c *Client, parentRef, title, desc string) error {
	parentGlobalID, projTitle, _, err := c.resolveTask(parentRef)
	if err != nil {
		return err
	}
	var parentTask TaskBrief
	if err := c.do("GET", fmt.Sprintf("/tasks/%d", parentGlobalID), nil, &parentTask); err != nil {
		return err
	}
	pid := parentTask.ProjectID

	var created TaskBrief
	payload := map[string]any{
		"title":       title,
		"description": desc,
	}
	if err := c.do("PUT", fmt.Sprintf("/projects/%d/tasks", pid), payload, &created); err != nil {
		return err
	}

	rel := map[string]any{
		"other_task_id": parentGlobalID,
		"relation_kind": "parenttask",
	}
	_ = c.do("PUT", fmt.Sprintf("/tasks/%d/relations", created.ID), rel, nil)

	if viewID, buckets, err := c.getKanbanBuckets(pid); err == nil {
		for _, b := range buckets {
			if strings.Contains(strings.ToLower(b.Title), "ready") {
				_ = c.do("POST", fmt.Sprintf("/projects/%d/views/%d/buckets/%d/tasks", pid, viewID, b.ID), map[string]int{"task_id": created.ID}, nil)
				break
			}
		}
	}

	fmt.Printf("Created %s#%d (id:%d) under %s -> Ready: %s\n", projTitle, created.Index, created.ID, parentRef, title)
	return nil
}

func cmdSearch(c *Client, query string) error {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return fmt.Errorf("search query cannot be empty")
	}
	var projects []Project
	if err := c.do("GET", "/projects", nil, &projects); err != nil {
		return err
	}
	count := 0
	for _, p := range projects {
		if p.ID <= 0 {
			continue
		}
		_, buckets, err := c.getKanbanBuckets(p.ID)
		if err != nil {
			continue
		}
		for _, b := range buckets {
			for _, t := range b.Tasks {
				haystack := strings.ToLower(t.Title + " " + t.Description)
				if strings.Contains(haystack, q) {
					status := "Open"
					if t.Done {
						status = "Done"
					}
					fmt.Printf("%-26s [%-17s] (%s) %s\n", fmt.Sprintf("%s#%d", p.Title, t.Index), b.Title, status, t.Title)
					count++
				}
			}
		}
	}
	if count == 0 {
		fmt.Printf("No tasks matching %q across any project.\n", query)
	}
	return nil
}

func cmdRelate(c *Client, ref, otherRef, kind string) error {
	globalID, _, _, err := c.resolveTask(ref)
	if err != nil {
		return err
	}
	otherGlobalID, _, _, err := c.resolveTask(otherRef)
	if err != nil {
		return err
	}
	if strings.TrimSpace(kind) == "" {
		kind = "related"
	}
	rel := map[string]any{
		"other_task_id": otherGlobalID,
		"relation_kind": kind,
	}
	if err := c.do("PUT", fmt.Sprintf("/tasks/%d/relations", globalID), rel, nil); err != nil {
		return err
	}
	fmt.Printf("Linked %s (id:%d) --[%s]--> %s (id:%d)\n", ref, globalID, kind, otherRef, otherGlobalID)
	return nil
}

func cmdDelete(c *Client, refs ...string) error {
	for _, ref := range refs {
		globalID, projTitle, bucketName, err := c.resolveTask(ref)
		if err != nil {
			return err
		}
		if err := c.do("DELETE", fmt.Sprintf("/tasks/%d", globalID), nil, nil); err != nil {
			return fmt.Errorf("failed to delete %s (id:%d): %w", ref, globalID, err)
		}
		fmt.Printf("Deleted %s (id:%d) from %s [%s]\n", ref, globalID, projTitle, bucketName)
	}
	return nil
}

func cmdSyncTasks(c *Client, tasksPath string) error {
	raw, err := os.ReadFile(tasksPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", tasksPath, err)
	}
	lines := strings.Split(string(raw), "\n")

	var parentRef, specPath string
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "parent_ref:") {
			parentRef = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trim, "parent_ref:")), `"'`)
		} else if strings.HasPrefix(trim, "spec:") {
			specPath = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trim, "spec:")), `"'`)
		}
	}
	if parentRef == "" {
		return fmt.Errorf("missing 'parent_ref:' in %s frontmatter", tasksPath)
	}

	created := 0
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "- [ ] **Task ") {
			continue
		}
		parts := strings.SplitN(trim, "|", 3)
		if len(parts) < 3 {
			continue
		}
		targetFile := strings.Trim(strings.TrimSpace(parts[1]), "`")
		titleAndDesc := strings.TrimSpace(parts[2])
		title := titleAndDesc
		if len(title) > 100 {
			title = title[:100]
		}
		desc := fmt.Sprintf("Spec: %s\nTasks: %s\nTarget File: %s\n\n%s", specPath, tasksPath, targetFile, titleAndDesc)

		out, err := captureStdout(func() error {
			return cmdCreate(c, parentRef, title, desc)
		})
		if err != nil {
			return fmt.Errorf("create task %q: %w", title, err)
		}

		// Extract the full project#index ref (preserving spaces in project titles)
		ref := ""
		if afterCreated, ok := strings.CutPrefix(out, "Created "); ok {
			if idx := strings.Index(afterCreated, " (id:"); idx > 0 {
				ref = strings.TrimSpace(afterCreated[:idx])
			}
		}
		if ref == "" {
			ref = fmt.Sprintf("Task %d", created+1)
		}

		lines[i] = fmt.Sprintf("- [ ] **%s** | `%s` | %s", ref, targetFile, titleAndDesc)
		fmt.Print(out)
		created++
	}

	if created == 0 {
		return fmt.Errorf("no '- [ ] **Task N** | `file` | description' lines found in %s", tasksPath)
	}
	if err := os.WriteFile(tasksPath, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		return fmt.Errorf("write updated %s: %w", tasksPath, err)
	}
	fmt.Printf("Synced %d tasks into %s\n", created, tasksPath)
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: vikunja-sync [commit | pull REF | push REF BUCKET [COMMENT] | create PARENT_REF TITLE [DESC] | board | list [PROJECT] [BUCKET] | projects | search QUERY | relate REF OTHER_REF [KIND]]")
		os.Exit(1)
	}
	c, err := newClient()
	if err != nil {
		if os.Args[1] == "commit" {
			fmt.Printf("[vikunja-sync] Skipping: %v\n", err)
			return
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "commit":
		if err := cmdCommit(c); err != nil {
			fmt.Printf("[vikunja-sync] Warning: %v\n", err)
		}
	case "pull":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync pull REF (e.g. inbox#8)")
			os.Exit(1)
		}
		if err := cmdPull(c, os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "push":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync push REF BUCKET [COMMENT]")
			os.Exit(1)
		}
		comment := ""
		if len(os.Args) >= 5 {
			comment = strings.Join(os.Args[4:], " ")
		}
		if err := cmdPush(c, os.Args[2], os.Args[3], comment); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "create":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync create PARENT_REF TITLE [DESCRIPTION]")
			os.Exit(1)
		}
		desc := ""
		if len(os.Args) >= 5 {
			desc = strings.Join(os.Args[4:], " ")
		}
		if err := cmdCreate(c, os.Args[2], os.Args[3], desc); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "http-mcp":
		if err := cmdHTTPMCP(c, "0.0.0.0:3457"); err != nil {
			fmt.Fprintf(os.Stderr, "HTTP MCP Error: %v\n", err)
			os.Exit(1)
		}
	case "mcp":
		if err := cmdMCP(c); err != nil {
			fmt.Fprintf(os.Stderr, "MCP Error: %v\n", err)
			os.Exit(1)
		}
	case "board":
		if err := cmdBoard(c); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "list":
		proj := "Inbox"
		bucket := ""
		if len(os.Args) >= 3 {
			proj = os.Args[2]
		}
		if len(os.Args) >= 4 {
			bucket = os.Args[3]
		}
		if err := cmdList(c, proj, bucket); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}	
	case "search":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync search QUERY")
			os.Exit(1)
		}
		if err := cmdSearch(c, strings.Join(os.Args[2:], " ")); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "relate":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync relate REF OTHER_REF [KIND]")
			os.Exit(1)
		}
		kind := "related"
		if len(os.Args) >= 5 {
			kind = os.Args[4]
		}
		if err := cmdRelate(c, os.Args[2], os.Args[3], kind); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "delete":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync delete REF [REF...]")
			os.Exit(1)
		}
		if err := cmdDelete(c, os.Args[2:]...); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "sync-tasks":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: vikunja-sync sync-tasks PATH_TO_TASKS_MD")
			os.Exit(1)
		}
		if err := cmdSyncTasks(c, os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func cmdProjects(c *Client) error {
	var projects []Project
	if err := c.do("GET", "/projects", nil, &projects); err != nil {
		return err
	}
	titlesByID := make(map[int]string)
	for _, p := range projects {
		if p.ID > 0 {
			titlesByID[p.ID] = p.Title
		}
	}
	for _, p := range projects {
		if p.ID <= 0 {
			continue
		}
		if p.ParentProjectID > 0 {
			fmt.Printf("id=%-3d title=%q parent_id=%d (%q)\n", p.ID, p.Title, p.ParentProjectID, titlesByID[p.ParentProjectID])
		} else {
			fmt.Printf("id=%-3d title=%q (root)\n", p.ID, p.Title)
		}
	}
	return nil
}

func cmdCreateProject(c *Client, title, parentProjectQuery string) error {
	payload := map[string]any{"title": title}
	if strings.TrimSpace(parentProjectQuery) != "" {
		var projects []Project
		if err := c.do("GET", "/projects", nil, &projects); err == nil {
			q := strings.ToLower(strings.TrimSpace(parentProjectQuery))
			for _, p := range projects {
				if p.ID > 0 && strings.Contains(strings.ToLower(p.Title), q) {
					payload["parent_project_id"] = p.ID
					break
				}
			}
		}
	}

	var created Project
	if err := c.do("PUT", "/projects", payload, &created); err != nil {
		return err
	}
	if viewID, buckets, err := c.getKanbanBuckets(created.ID); err == nil {
		existing := make(map[string]bool)
		for _, b := range buckets {
			existing[strings.ToLower(strings.TrimSpace(b.Title))] = true
		}
		for _, col := range []string{"Backlog", "Ready", "In Progress", "Verify & Document", "Done"} {
			if !existing[strings.ToLower(col)] {
				_ = c.do("PUT", fmt.Sprintf("/projects/%d/views/%d/buckets", created.ID, viewID), map[string]any{"title": col}, nil)
			}
		}
	}
	fmt.Printf("Created project id=%d title=%q (parent=%q)\n", created.ID, created.Title, parentProjectQuery)
	return nil
}

func cmdMoveProject(c *Client, ref, targetProjectQuery string) error {
	globalID, _, _, err := c.resolveTask(ref)
	if err != nil {
		return err
	}
	var projects []Project
	if err := c.do("GET", "/projects", nil, &projects); err != nil {
		return err
	}
	q := strings.ToLower(strings.TrimSpace(targetProjectQuery))
	var targetProj *Project

	for i := range projects {
		if projects[i].ID <= 0 {
			continue
		}
		if strings.ToLower(strings.TrimSpace(projects[i].Title)) == q || strconv.Itoa(projects[i].ID) == q {
			targetProj = &projects[i]
			break
		}
	}
	if targetProj == nil {
		for i := range projects {
			if projects[i].ID > 0 && strings.Contains(strings.ToLower(projects[i].Title), q) {
				targetProj = &projects[i]
				break
			}
		}
	}
	if targetProj == nil {
		return fmt.Errorf("no project matching %q", targetProjectQuery)
	}

	var rawTask map[string]any
	if err := c.do("GET", fmt.Sprintf("/tasks/%d", globalID), nil, &rawTask); err != nil {
		return err
	}
	rawTask["project_id"] = targetProj.ID
	var updated TaskBrief
	if err := c.do("POST", fmt.Sprintf("/tasks/%d", globalID), rawTask, &updated); err != nil {
		return err
	}
	newIndex := updated.Index
	if newIndex == 0 {
		if _, buckets, err := c.getKanbanBuckets(targetProj.ID); err == nil {
			for _, b := range buckets {
				for _, t := range b.Tasks {
					if t.ID == globalID && t.Index > 0 {
						newIndex = t.Index
						break
					}
				}
			}
		}
	}
	if newIndex > 0 {
		fmt.Printf("Moved %s (id:%d) -> %s#%d\n", ref, globalID, targetProj.Title, newIndex)
	} else {
		fmt.Printf("Moved %s (id:%d) -> #%d (%s)\n", ref, globalID, globalID, targetProj.Title)
	}
	return nil
}