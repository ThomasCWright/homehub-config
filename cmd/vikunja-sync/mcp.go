package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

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

func mcpToolsList() []map[string]any {
	return []map[string]any{
		{
			"name":        "projects",
			"description": "List all existing Vikunja projects and their parent/child hierarchy.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filter": map[string]any{"type": "string", "description": "Optional substring filter (leave empty to list all projects)"},
				},
			},
		},
		{
			"name":        "create_project",
			"description": "Create a new Vikunja project with standard 5-column Kanban board (ONLY call after user approves the project name).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":          map[string]any{"type": "string", "description": "Title of the new Vikunja project"},
					"parent_project": map[string]any{"type": "string", "description": "Optional parent project title or ID to nest under"},
				},
				"required": []string{"title"},
			},
		},
		{
			"name":        "move_project",
			"description": "Move a card (e.g. inbox#3) into an existing target project and return its new project#index ref.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":     map[string]any{"type": "string", "description": "Composite project#index ref of the card to move (e.g. inbox#9)"},
					"project": map[string]any{"type": "string", "description": "Exact target project title or numeric project ID"},
				},
				"required": []string{"ref", "project"},
			},
		},
		{
			"name":        "board",
			"description": "List active Vikunja cards in Ready, In Progress, and Verify & Document across all projects.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filter": map[string]any{"type": "string", "description": "Optional substring filter (leave empty to list all active cards)"},
				},
			},
		},
		{
			"name":        "list",
			"description": "List all tasks in a specific Vikunja project (e.g. 'Inbox') across all buckets including Backlog.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"project": map[string]any{"type": "string", "description": "Project title (e.g. 'Inbox') or project ID"},
					"bucket":  map[string]any{"type": "string", "description": "Optional Kanban bucket filter (Backlog, Ready, In Progress, Verify & Document, Done)"},
				},
				"required": []string{"project"},
			},
		},
		{
			"name":        "pull",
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
			"name":        "push",
			"description": "Move a Vikunja ticket to a target Kanban bucket (Backlog, Ready, In Progress, Verify & Document, Done) and optionally comment.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":     map[string]any{"type": "string", "description": "Composite project#index ref (e.g. inbox#3)"},
					"bucket":  map[string]any{"type": "string", "description": "Target Kanban bucket (Backlog, Ready, In Progress, Verify & Document, Done)"},
					"comment": map[string]any{"type": "string", "description": "Optional comment to post on the ticket"},
				},
				"required": []string{"ref", "bucket"},
			},
		},
		{
			"name":        "create",
			"description": "Create an atomic child ticket linked to a parent Epic in Vikunja's Ready bucket.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"parent_ref":  map[string]any{"type": "string", "description": "Composite project#index ref of the parent Epic"},
					"title":       map[string]any{"type": "string", "description": "Title of the child ticket"},
					"description": map[string]any{"type": "string", "description": "Detailed description and acceptance criteria"},
				},
				"required": []string{"parent_ref", "title"},
			},
		},
		{
			"name":        "relate",
			"description": "Link a Vikunja ticket to an earlier or related ticket (e.g. linking a refinement card to the original completed ticket).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":       map[string]any{"type": "string", "description": "Composite project#index ref of the current ticket (e.g. backlog#7)"},
					"other_ref": map[string]any{"type": "string", "description": "Composite project#index ref of the original/related ticket (e.g. dialysis#2)"},
					"kind":      map[string]any{"type": "string", "description": "Relation kind: 'related' (default), 'precedes', or 'parenttask'"},
				},
				"required": []string{"ref", "other_ref"},
			},
		},
		{
			"name":        "search",
			"description": "Search all Vikunja projects and buckets (including Backlog and Done) by keyword to find baseline or overlapping cards.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Case-insensitive keyword to match against task titles and descriptions"},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "sync_tasks",
			"description": "Read a tasks.md file, create all unchecked Task N items sequentially in Vikunja Ready, and stamp their real project#index refs back into tasks.md.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"filepath": map[string]any{"type": "string", "description": "Workspace-relative path to tasks.md (e.g. specs/dialysis-timer/tasks.md)"},
				},
				"required": []string{"filepath"},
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
				"serverInfo":      map[string]any{"name": "vikunja", "version": "2.0.0"},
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
		case "projects":
			textOut, callErr = captureStdout(func() error { return cmdProjects(c) })
		case "create_project":
			title, _ := params.Arguments["title"].(string)
			parentProj, _ := params.Arguments["parent_project"].(string)
			textOut, callErr = captureStdout(func() error { return cmdCreateProject(c, title, parentProj) })
		case "move_project":
			ref, _ := params.Arguments["ref"].(string)
			proj, _ := params.Arguments["project"].(string)
			textOut, callErr = captureStdout(func() error { return cmdMoveProject(c, ref, proj) })
		case "board":
			textOut, callErr = captureStdout(func() error { return cmdBoard(c) })
		case "list":
			project, _ := params.Arguments["project"].(string)
			bucket, _ := params.Arguments["bucket"].(string)
			textOut, callErr = captureStdout(func() error { return cmdList(c, project, bucket) })
		case "pull":
			ref, _ := params.Arguments["ref"].(string)
			textOut, callErr = captureStdout(func() error { return cmdPull(c, ref) })
		case "push":
			ref, _ := params.Arguments["ref"].(string)
			bucket, _ := params.Arguments["bucket"].(string)
			comment, _ := params.Arguments["comment"].(string)
			textOut, callErr = captureStdout(func() error { return cmdPush(c, ref, bucket, comment) })
		case "create":
			parentRef, _ := params.Arguments["parent_ref"].(string)
			title, _ := params.Arguments["title"].(string)
			desc, _ := params.Arguments["description"].(string)
			textOut, callErr = captureStdout(func() error { return cmdCreate(c, parentRef, title, desc) })
		case "relate":
			ref, _ := params.Arguments["ref"].(string)
			otherRef, _ := params.Arguments["other_ref"].(string)
			kind, _ := params.Arguments["kind"].(string)
			textOut, callErr = captureStdout(func() error { return cmdRelate(c, ref, otherRef, kind) })
		case "search":
			query, _ := params.Arguments["query"].(string)
			textOut, callErr = captureStdout(func() error { return cmdSearch(c, query) })
		case "sync_tasks":
			fp, _ := params.Arguments["filepath"].(string)
			textOut, callErr = captureStdout(func() error { return cmdSyncTasks(c, fp) })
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
	fmt.Printf("Serving Vikunja MCP over HTTP on %s/mcp\n", addr)
	return http.ListenAndServe(addr, nil)
}
