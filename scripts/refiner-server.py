#!/usr/bin/env python3
import json
import os
import re
import sqlite3
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

VIKUNJA_URL = os.environ["VIKUNJA_URL"].rstrip("/")
VIKUNJA_TOKEN = os.environ["VIKUNJA_TOKEN"]

OLLAMA_LOCAL_URL = os.environ.get("OLLAMA_LOCAL_URL", "http://localhost:11434/api/chat")
OLLAMA_LOCAL_MODEL = os.environ.get("OLLAMA_LOCAL_MODEL", "qwen2.5:7b")
OLLAMA_WIN_URL = os.environ.get("OLLAMA_WIN_URL", "http://win-desktop:11434/api/chat")
OLLAMA_WIN_MODEL = os.environ.get("OLLAMA_WIN_MODEL", "qwen2.5:14b")

BACKLOG_NAME = os.environ.get("BUCKET_BACKLOG_NAME", "Backlog").lower()
READY_NAME = os.environ.get("BUCKET_READY_NAME", "Ready").lower()

REPO_DIR = Path("/home/thomaswright/homehub-config")
DB_DIR = REPO_DIR / "refiner"
DB_DIR.mkdir(parents=True, exist_ok=True)
DB_PATH = DB_DIR / "sessions.db"


def init_db():
    with sqlite3.connect(DB_PATH) as conn:
        conn.execute("""
            CREATE TABLE IF NOT EXISTS sessions (
                task_id INTEGER PRIMARY KEY,
                title TEXT NOT NULL,
                project_id INTEGER NOT NULL,
                view_id INTEGER DEFAULT 0,
                messages_json TEXT NOT NULL,
                updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
            )
        """)
        cols = [r[1] for r in conn.execute("PRAGMA table_info(sessions)").fetchall()]
        if "view_id" not in cols:
            conn.execute("ALTER TABLE sessions ADD COLUMN view_id INTEGER DEFAULT 0")


def load_context() -> str:
    arch = (REPO_DIR / "docs/ARCHITECTURE.md").read_text()[:4000]
    vision = (REPO_DIR / "docs/VISION.md").read_text()[:4000]
    return (
        "You are the Lead Systems Architect for Fedora HomeHub (192.168.0.119).\n"
        "Core constraints: Zero-Docker native systemd services, Caddy on port 80, "
        "SQLite/Vikunja, OliveTin, local voice/Piper TTS, and high accessibility for elderly parents.\n\n"
        f"=== ARCHITECTURE.md ===\n{arch}\n\n=== VISION.md ===\n{vision}"
    )


def vikunja_api(method: str, path: str, payload: dict | None = None):
    url = f"{VIKUNJA_URL}{path}"
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(
        url,
        data=data,
        method=method,
        headers={
            "Authorization": f"Bearer {VIKUNJA_TOKEN}",
            "Content-Type": "application/json",
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            raw = resp.read().decode("utf-8")
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"Vikunja {method} {path} -> HTTP {e.code}: {detail}") from e


def find_project_kanban(project_id: int) -> tuple[int | None, int | None, int | None]:
    views = vikunja_api("GET", f"/projects/{project_id}/views")
    if isinstance(views, dict) and "items" in views:
        views = views["items"]
    kanban = next((v for v in (views or []) if v.get("view_kind") == "kanban"), None)
    if not kanban:
        return None, None, None
    view_id = kanban["id"]
    buckets = vikunja_api("GET", f"/projects/{project_id}/views/{view_id}/buckets")
    if isinstance(buckets, dict) and "items" in buckets:
        buckets = buckets["items"]
    backlog_id = next((b["id"] for b in (buckets or []) if b["title"].strip().lower() == BACKLOG_NAME), None)
    ready_id = next((b["id"] for b in (buckets or []) if b["title"].strip().lower() == READY_NAME), None)
    if backlog_id is None and kanban.get("default_bucket_id"):
        backlog_id = kanban["default_bucket_id"]
    return view_id, backlog_id, ready_id


def create_parked_idea(project_id: int, title: str, notes: str = "", parent_task_id: int | None = None) -> dict:
    view_id, backlog_id, _ = find_project_kanban(project_id)
    desc = notes.strip()
    if parent_task_id:
        origin_note = f"Spun off from task #{parent_task_id} during refinement (parked for later)."
        desc = f"{desc}\n\n{origin_note}".strip() if desc else origin_note

    payload = {"title": title.strip(), "description": desc}
    if backlog_id:
        payload["bucket_id"] = backlog_id

    created = vikunja_api("PUT", f"/projects/{project_id}/tasks", payload)
    new_id = created.get("id")
    if new_id and view_id and backlog_id:
        try:
            vikunja_api(
                "POST",
                f"/projects/{project_id}/views/{view_id}/buckets/{backlog_id}/tasks",
                {"task_id": new_id},
            )
        except Exception:
            pass
    return created


def ollama_chat(messages: list[dict], tier: str = "local") -> str:
    url = OLLAMA_WIN_URL if tier == "win" else OLLAMA_LOCAL_URL
    model = OLLAMA_WIN_MODEL if tier == "win" else OLLAMA_LOCAL_MODEL
    payload = {
        "model": model,
        "messages": messages,
        "stream": False,
        "options": {
            "temperature": 0.2,
            "num_ctx": 8192,
            "repeat_penalty": 1.15,
        },
    }
    req = urllib.request.Request(
        url,
        data=json.dumps(payload).encode("utf-8"),
        method="POST",
        headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=180) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return data["message"]["content"].strip()


def extract_park_requests_deterministic(user_text: str, project_id: int, parent_task_id: int, tier: str) -> list[dict]:
    """Deterministically detect when the user asks to park/create spin-off ideas and create them via API."""
    if not re.search(r"\b(park|parked|create\s+(?:a\s+)?new\s+idea|spin\s*off)\b", user_text, re.I):
        return []

    extractor_messages = [
        {
            "role": "system",
            "content": (
                "Extract ONLY new spin-off ideas that the user explicitly asked to create or park for later. "
                'Output valid JSON as a list of objects: [{"title": "...", "notes": "..."}]. '
                "If none were requested, output []. Do not output markdown fences or any other text."
            ),
        },
        {"role": "user", "content": user_text},
    ]
    raw = ollama_chat(extractor_messages, tier=tier)
    raw = re.sub(r"^```(?:json)?\s*|\s*```$", "", raw.strip(), flags=re.I)

    try:
        items = json.loads(raw)
    except Exception:
        return []

    created_list = []
    if isinstance(items, list):
        for item in items:
            if not isinstance(item, dict):
                continue
            title = str(item.get("title", "")).strip()
            notes = str(item.get("notes", "")).strip()
            if not title:
                continue
            try:
                created = create_parked_idea(project_id, title, notes, parent_task_id)
                created_list.append({"id": created.get("id", "?"), "title": title})
            except Exception as exc:
                created_list.append({"id": "ERROR", "title": f"{title} ({exc})"})
    return created_list


def save_session(task_id: int, title: str, project_id: int, view_id: int, messages: list[dict]):
    with sqlite3.connect(DB_PATH) as conn:
        conn.execute(
            """
            INSERT INTO sessions (task_id, title, project_id, view_id, messages_json, updated_at)
            VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
            ON CONFLICT(task_id) DO UPDATE SET
                view_id = excluded.view_id,
                messages_json = excluded.messages_json,
                updated_at = CURRENT_TIMESTAMP
            """,
            (task_id, title, project_id, view_id, json.dumps(messages)),
        )


def get_session(task_id: int):
    with sqlite3.connect(DB_PATH) as conn:
        row = conn.execute(
            "SELECT task_id, title, project_id, view_id, messages_json FROM sessions WHERE task_id = ?",
            (task_id,),
        ).fetchone()
    if not row:
        return None
    return {
        "task_id": row[0],
        "title": row[1],
        "project_id": row[2],
        "view_id": row[3],
        "messages": json.loads(row[4]),
    }


SYSTEM_RULES = """
STRICT CONVERSATION RULES:
1. NEVER repeat or re-ask a question that Thomas has already answered.
2. NEVER invent or hallucinate answers on Thomas's behalf (do NOT write "Answer:" blocks).
3. Start EVERY reply with a brief 2-4 bullet "Confirmed so far:" recap of what Thomas just decided, so he knows you understood him.
4. Any spin-off ideas Thomas asked to park have ALREADY been created in Vikunja Backlog by the backend. Do NOT ask follow-up questions about parked/out-of-scope ideas. Keep all questions strictly focused on the active task.
5. Ask ONLY 2 or 3 NEW, high-value follow-up questions about unresolved details of the ACTIVE task.
6. When all major technical details are clear, explicitly tell Thomas: "We have everything needed—click Approve & Push to Ready whenever you're satisfied, or add any final tweaks."
"""


class RefinerHandler(BaseHTTPRequestHandler):
    def _send_json(self, status: int, data: dict | list):
        body = json.dumps(data).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def _read_json(self) -> dict:
        length = int(self.headers.get("Content-Length", 0))
        return json.loads(self.rfile.read(length).decode("utf-8")) if length else {}

    def do_GET(self):
        if self.path == "/refine/api/backlog":
            try:
                projects = vikunja_api("GET", "/projects")
                if isinstance(projects, dict) and "items" in projects:
                    projects = projects["items"]

                project_list = []
                backlog_tasks = []
                for proj in (projects or []):
                    pid = proj["id"]
                    if pid < 0:
                        continue
                    project_list.append({"id": pid, "title": proj.get("title", f"Project {pid}")})
                    view_id, backlog_id, _ = find_project_kanban(pid)
                    if not view_id or not backlog_id:
                        continue
                    view_tasks = vikunja_api("GET", f"/projects/{pid}/views/{view_id}/tasks")
                    if isinstance(view_tasks, dict) and "items" in view_tasks:
                        view_tasks = view_tasks["items"]

                    for entry in (view_tasks or []):
                        if "tasks" in entry and entry.get("id") == backlog_id:
                            candidates = entry.get("tasks") or []
                        elif entry.get("bucket_id") == backlog_id:
                            candidates = [entry]
                        else:
                            candidates = []

                        for t in candidates:
                            if t.get("done"):
                                continue
                            desc = (t.get("description") or "").strip()
                            if "## Goal" not in desc:
                                backlog_tasks.append({
                                    "id": t["id"],
                                    "title": t["title"],
                                    "project_id": pid,
                                    "project_title": proj.get("title", ""),
                                    "view_id": view_id,
                                    "description": desc,
                                })
                self._send_json(200, {"tasks": backlog_tasks, "projects": project_list})
            except Exception as exc:
                self._send_json(500, {"error": str(exc)})
        else:
            self._send_json(404, {"error": "Not found"})

    def do_POST(self):
        try:
            body = self._read_json()
            tier = body.get("tier", "local")

            if self.path == "/refine/api/ideas/create":
                title = (body.get("title") or "").strip()
                notes = (body.get("notes") or "").strip()
                if not title:
                    self._send_json(400, {"error": "Title is required"})
                    return

                project_id = body.get("project_id")
                if not project_id:
                    projects = vikunja_api("GET", "/projects")
                    if isinstance(projects, dict) and "items" in projects:
                        projects = projects["items"]
                    valid = [p for p in (projects or []) if p["id"] > 0]
                    if not valid:
                        self._send_json(400, {"error": "No Vikunja projects found"})
                        return
                    project_id = valid[0]["id"]

                created = create_parked_idea(int(project_id), title, notes)
                self._send_json(200, {
                    "id": created.get("id"),
                    "title": title,
                    "project_id": int(project_id),
                })

            elif self.path == "/refine/api/session/start":
                task_id = int(body["task_id"])
                existing = get_session(task_id)
                if existing and not body.get("reset"):
                    visible = [m for m in existing["messages"] if m["role"] != "system"]
                    self._send_json(200, {"task_id": task_id, "title": existing["title"], "messages": visible})
                    return

                task = vikunja_api("GET", f"/tasks/{task_id}")
                title = task["title"]
                project_id = task["project_id"]
                view_id, _, _ = find_project_kanban(project_id)
                notes = (task.get("description") or "").strip()

                system_prompt = (
                    f"{load_context()}\n\n"
                    "You are in an interactive refinement session with Thomas.\n"
                    f"{SYSTEM_RULES}"
                )
                user_seed = (
                    f'I want to refine Backlog idea #{task_id}: "{title}". '
                    "Ask me 3 initial focused questions to get started."
                )
                if notes:
                    user_seed += f"\nInitial notes: {notes}"

                messages = [
                    {"role": "system", "content": system_prompt},
                    {"role": "user", "content": user_seed},
                ]
                reply = ollama_chat(messages, tier=tier)
                messages.append({"role": "assistant", "content": reply})
                save_session(task_id, title, project_id, view_id or 0, messages)

                visible = [m for m in messages if m["role"] != "system"]
                self._send_json(200, {"task_id": task_id, "title": title, "messages": visible})

            elif self.path == "/refine/api/session/chat":
                task_id = int(body["task_id"])
                user_text = body["message"].strip()
                session = get_session(task_id)
                if not session:
                    self._send_json(404, {"error": "Session not found; call /start first"})
                    return

                parked = extract_park_requests_deterministic(
                    user_text, session["project_id"], task_id, tier
                )

                messages = session["messages"]
                messages[0]["content"] = (
                    f"{load_context()}\n\n"
                    "You are in an interactive refinement session with Thomas.\n"
                    f"{SYSTEM_RULES}"
                )

                augmented_user = user_text
                if parked:
                    park_summary = ", ".join(f"#{p['id']} '{p['title']}'" for p in parked)
                    augmented_user += f"\n\n[System Note: Backend created parked Backlog cards: {park_summary}]"

                messages.append({"role": "user", "content": augmented_user})
                reply = ollama_chat(messages, tier=tier)

                if parked:
                    badges = "\n".join(f"📌 Parked in Vikunja Backlog: #{p['id']} — {p['title']}" for p in parked)
                    reply = f"{badges}\n\n{reply}"

                messages[-1]["content"] = user_text
                messages.append({"role": "assistant", "content": reply})
                save_session(task_id, session["title"], session["project_id"], session["view_id"], messages)

                visible = [m for m in messages if m["role"] != "system"]
                self._send_json(200, {"task_id": task_id, "messages": visible, "parked": parked})

            elif self.path == "/refine/api/session/finalize":
                task_id = int(body["task_id"])
                session = get_session(task_id)
                if not session:
                    self._send_json(404, {"error": "Session not found"})
                    return

                messages = list(session["messages"])
                messages.append({
                    "role": "user",
                    "content": (
                        "We have enough detail. Synthesize ONLY what Thomas actually confirmed in this "
                        "conversation (do not invent unconfirmed hardware like LEDs) into a clean, "
                        "implementation-ready Markdown Build Specification with these exact headings:\n"
                        "## Goal\n"
                        "## User Interaction & Accessibility\n"
                        "## Architecture & Components (Fedora systemd / Caddy / SQLite / Voice)\n"
                        "## Implementation Steps\n"
                        "## Acceptance Criteria\n\n"
                        "Output ONLY the Markdown specification."
                    ),
                })
                spec_markdown = ollama_chat(messages, tier=tier)

                pid = session["project_id"]
                view_id, _, ready_bucket_id = find_project_kanban(pid)

                vikunja_api("POST", f"/tasks/{task_id}", {"description": spec_markdown})

                moved = False
                if view_id and ready_bucket_id:
                    vikunja_api(
                        "POST",
                        f"/projects/{pid}/views/{view_id}/buckets/{ready_bucket_id}/tasks",
                        {"task_id": task_id},
                    )
                    moved = True

                vikunja_api(
                    "PUT",
                    f"/tasks/{task_id}/comments",
                    {"comment": "Interactive refinement completed via HomeHub Refiner. Card moved to **Ready**."},
                )
                self._send_json(200, {
                    "task_id": task_id,
                    "moved_to_ready": moved,
                    "spec": spec_markdown,
                })
            else:
                self._send_json(404, {"error": "Not found"})
        except Exception as exc:
            self._send_json(500, {"error": str(exc)})


if __name__ == "__main__":
    init_db()
    server = ThreadingHTTPServer(("127.0.0.1", 8099), RefinerHandler)
    print("HomeHub Interactive Refiner listening on localhost:8099")
    server.serve_forever()
