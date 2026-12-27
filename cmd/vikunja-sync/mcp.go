package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const repoRoot = "/home/thomaswright/homehub-config"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func captureStdout(fn func() error) (string, error) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	return buf.String(), err
}

func safeRepoPath(rel string) (string, error) {
	trimmed := strings.TrimSpace(rel)
	trimmed = strings.TrimPrefix(trimmed, repoRoot)
	clean := strings.TrimPrefix(trimmed, "/")
	full := filepath.Clean(filepath.Join(repoRoot, clean))
	if full != repoRoot && !strings.HasPrefix(full, repoRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("path outside workspace: %s", rel)
	}
	return full, nil
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "#", "-")
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func mcpToolsList() []map[string]any {
	return []map[string]any{
		{
			"name":        "vikunja_projects",
			"description": "List all existing Vikunja projects.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "vikunja_create_project",
			"description": "Create a new Vikunja project with standard 5-column Kanban board (ONLY call after user approves the project name).",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}, "parent_project": map[string]any{"type": "string", "description": "Optional parent Domain Project title to nest under"}}, "required": []string{"title"}},
		},
		{
			"name":        "vikunja_move_project",
			"description": "Move a card (e.g. inbox#3) into an existing target project and return its new project#index ref.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"ref": map[string]any{"type": "string"}, "project": map[string]any{"type": "string"}}, "required": []string{"ref", "project"}},
		},
		{
			"name":        "vikunja_board",
			"description": "List active Vikunja cards in Ready, In Progress, and Verify & Document across all projects.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "vikunja_list",
			"description": "List all tasks in a specific Vikunja project (e.g. 'Inbox') across all buckets including Backlog.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"project": map[string]any{
						"type":        "string",
						"description": "Project title (e.g. 'Inbox') or project ID",
					},
					"bucket": map[string]any{
						"type":        "string",
						"description": "Optional Kanban bucket filter (Backlog, Ready, In Progress, Verify & Document, Done)",
					},
				},
				"required": []string{"project"},
			},
		},
		{
			"name":        "vikunja_pull",
			"description": "Fetch full details (title, description, project, bucket) for a Vikunja ticket ref like inbox#3.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Composite project#index ref (e.g. inbox#3)"},
				},
				"required": []string{"ref"},
			},
		},
		{
			"name":        "vikunja_push",
			"description": "Move a Vikunja ticket to a target Kanban bucket (Backlog, Ready, In Progress, Verify & Document, Done) and optionally comment.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":     map[string]any{"type": "string"},
					"bucket":  map[string]any{"type": "string"},
					"comment": map[string]any{"type": "string"},
				},
				"required": []string{"ref", "bucket"},
			},
		},
		{
			"name":        "vikunja_create",
			"description": "Create an atomic child ticket linked to a parent Epic in Vikunja's Ready bucket.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"parent_ref":  map[string]any{"type": "string"},
					"title":       map[string]any{"type": "string"},
					"description": map[string]any{"type": "string"},
				},
				"required": []string{"parent_ref", "title"},
			},
		},
		{
			"name":        "speckit_scaffold",
			"description": "Create a Spec Kit feature folder named directly after the Vikunja ref (e.g. specs/inbox-3-remove-python-from-homehub/spec.md).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":   map[string]any{"type": "string", "description": "Composite Vikunja ref (e.g. inbox#3)"},
					"title": map[string]any{"type": "string", "description": "Feature title from Vikunja card"},
				},
				"required": []string{"ref", "title"},
			},
		},
		{
			"name":        "workspace_read",
			"description": "Read any file inside ~/homehub-config.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{"type": "string"},
				},
				"required": []string{"path"},
			},
		},
		{
			"name":        "workspace_write",
			"description": "Write or overwrite a file inside ~/homehub-config (e.g. specs/inbox-3-.../spec.md).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":    map[string]any{"type": "string"},
					"content": map[string]any{"type": "string"},
				},
				"required": []string{"path", "content"},
			},
		},
	}
}

func handleRPC(c *Client, req rpcRequest) *rpcResponse {
	if req.ID == nil {
		return nil
	}
	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "homehub-vikunja-mcp", "version": "1.2.0"},
			},
		}
	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": mcpToolsList()},
		}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.Unmarshal(req.Params, &params)

		var textOut string
		var callErr error
		switch params.Name {
		case "vikunja_projects":
			textOut, callErr = captureStdout(func() error { return cmdProjects(c) })
		case "vikunja_create_project":
			title, _ := params.Arguments["title"].(string)
			parentProj, _ := params.Arguments["parent_project"].(string)
			textOut, callErr = captureStdout(func() error { return cmdCreateProject(c, title, parentProj) })
		case "vikunja_move_project":
			ref, _ := params.Arguments["ref"].(string)
			proj, _ := params.Arguments["project"].(string)
			textOut, callErr = captureStdout(func() error { return cmdMoveProject(c, ref, proj) })
		case "vikunja_board":
			textOut, callErr = captureStdout(func() error { return cmdBoard(c) })
		case "vikunja_list":
			project, _ := params.Arguments["project"].(string)
			bucket, _ := params.Arguments["bucket"].(string)
			textOut, callErr = captureStdout(func() error { return cmdList(c, project, bucket) })
		case "vikunja_pull":
			ref, _ := params.Arguments["ref"].(string)
			textOut, callErr = captureStdout(func() error { return cmdPull(c, ref) })
		case "vikunja_push":
			ref, _ := params.Arguments["ref"].(string)
			bucket, _ := params.Arguments["bucket"].(string)
			comment, _ := params.Arguments["comment"].(string)
			textOut, callErr = captureStdout(func() error { return cmdPush(c, ref, bucket, comment) })
		case "vikunja_create":
			parentRef, _ := params.Arguments["parent_ref"].(string)
			title, _ := params.Arguments["title"].(string)
			desc, _ := params.Arguments["description"].(string)
			textOut, callErr = captureStdout(func() error { return cmdCreate(c, parentRef, title, desc) })
		case "speckit_scaffold":
			ref, _ := params.Arguments["ref"].(string)
			title, _ := params.Arguments["title"].(string)
			folder := fmt.Sprintf("%s-%s", slugify(ref), slugify(title))
			relSpec := filepath.ToSlash(filepath.Join("specs", folder, "spec.md"))
			fullSpec := filepath.Join(repoRoot, relSpec)
			_ = os.MkdirAll(filepath.Dir(fullSpec), 0755)
			if _, err := os.Stat(fullSpec); os.IsNotExist(err) {
				_ = os.WriteFile(fullSpec, []byte("# "+title+"\n"), 0644)
			}
			_ = exec.Command("git", "-C", repoRoot, "checkout", "-B", folder).Run()
			textOut = fmt.Sprintf(`{"BRANCH_NAME": %q, "SPEC_FILE": %q, "FEATURE_DIR": %q}`, folder, relSpec, "specs/"+folder)
		case "workspace_read":
			rel, _ := params.Arguments["path"].(string)
			full, err := safeRepoPath(rel)
			if err != nil {
				callErr = err
			} else {
				data, err := os.ReadFile(full)
				textOut, callErr = string(data), err
			}
		case "workspace_write":
			rel, _ := params.Arguments["path"].(string)
			content, _ := params.Arguments["content"].(string)
			if content == "" {
				content, _ = params.Arguments["text"].(string)
			}
			if strings.TrimSpace(content) == "" {
				callErr = fmt.Errorf("content argument was empty; pass non-empty string in content")
			} else if full, err := safeRepoPath(rel); err != nil {
				callErr = err
			} else {
				_ = os.MkdirAll(filepath.Dir(full), 0755)
				callErr = os.WriteFile(full, []byte(content), 0644)
				if callErr == nil {
					textOut = fmt.Sprintf("Wrote %d bytes to %s", len(content), rel)
				}
			}
		default:
			callErr = fmt.Errorf("unknown tool: %s", params.Name)
		}

		isErr := false
		if callErr != nil {
			isErr = true
			textOut = fmt.Sprintf("Error: %v\n%s", callErr, textOut)
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": textOut}},
				"isError": isErr,
			},
		}
	default:
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   map[string]any{"code": -32601, "message": "Method not found"},
		}
	}
}

func cmdMCP(c *Client) error {
	_ = os.Chdir(repoRoot)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	enc := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		if resp := handleRPC(c, req); resp != nil {
			_ = enc.Encode(resp)
		}
	}
	return scanner.Err()
}

func cmdHTTPMCP(c *Client, addr string) error {
	_ = os.Chdir(repoRoot)
	http.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp := handleRPC(c, req)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
	fmt.Printf("Serving HomeHub Vikunja MCP over HTTP on %s/mcp\n", addr)
	return http.ListenAndServe(addr, nil)
}
