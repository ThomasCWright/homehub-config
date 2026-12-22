#!/usr/bin/env python3
"""
Git post-commit hook for ~/homehub-config -> Vikunja v2.8.0 bridge.

Usage:
  Include [#ID] in your commit message:
    git commit -m "Implement dialysis timer backend [#5]"
      -> Appends commit hash, message, and changed files as a Vikunja comment
      -> Moves card #5 to "Verify" (if Verify bucket exists) or "Done"

    git commit -m "Verify dialysis timer & update ARCHITECTURE.md [done #5]"
      -> Appends commit details
      -> Marks card #5 done=true and moves it to the "Done" bucket
"""

import json
import os
import re
import subprocess
import time
import urllib.error
import urllib.request
from pathlib import Path

ENV_PATH = Path("/etc/homehub/refiner.env")


def load_env(path: Path) -> dict:
    env = dict(os.environ)
    if not path.exists():
        return env
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#") or "=" not in line:
            continue
        k, v = line.split("=", 1)
        env[k.strip()] = v.strip().strip('"').strip("'")
    return env


def git_output(*args: str) -> str:
    return subprocess.check_output(["git", *args], text=True).strip()


def vikunja_api(base_url: str, token: str, method: str, path: str, payload: dict | None = None):
    url = f"{base_url}{path}"
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(
        url,
        data=data,
        method=method,
        headers={
            "Authorization": f"Bearer {token}",
            "Content-Type": "application/json",
        },
    )
    for attempt in range(4):
        try:
            with urllib.request.urlopen(req, timeout=15) as resp:
                raw = resp.read().decode("utf-8")
                return json.loads(raw) if raw else {}
        except urllib.error.HTTPError as e:
            detail = e.read().decode("utf-8", errors="replace")
            if e.code == 500 and "database is locked" in detail and attempt < 3:
                time.sleep(0.35 * (attempt + 1))
                continue
            raise RuntimeError(f"Vikunja {method} {path} -> HTTP {e.code}: {detail}") from e


def find_target_bucket(base_url: str, token: str, project_id: int, force_done: bool) -> tuple[int | None, int | None, bool]:
    """Returns (view_id, target_bucket_id, is_done_bucket)."""
    views = vikunja_api(base_url, token, "GET", f"/projects/{project_id}/views")
    if isinstance(views, dict) and "items" in views:
        views = views["items"]
    kanban = next((v for v in (views or []) if v.get("view_kind") == "kanban"), None)
    if not kanban:
        return None, None, False

    view_id = kanban["id"]
    buckets = vikunja_api(base_url, token, "GET", f"/projects/{project_id}/views/{view_id}/buckets")
    if isinstance(buckets, dict) and "items" in buckets:
        buckets = buckets["items"]

    by_title = {b["title"].strip().lower(): b["id"] for b in (buckets or [])}

    done_id = next((bid for title, bid in by_title.items() if "done" in title or "complete" in title), None)
    verify_id = next((bid for title, bid in by_title.items() if "verify" in title), None)

    if force_done or not verify_id:
        return view_id, done_id, True
    return view_id, verify_id, False


def main():
    env = load_env(ENV_PATH)
    base_url = env.get("VIKUNJA_URL", "").rstrip("/")
    token = env.get("VIKUNJA_TOKEN", "")
    if not base_url or not token:
        print("[vikunja-hook] Skipping: VIKUNJA_URL or VIKUNJA_TOKEN missing in /etc/homehub/refiner.env")
        return

    commit_msg = git_output("log", "-1", "--pretty=%B")
    # Match [#5], [done #5], [verify #5], etc.
    matches = re.findall(r"\[(?:(done|verify)\s*)?#(\d+)\]", commit_msg, flags=re.I)
    if not matches:
        return

    short_hash = git_output("log", "-1", "--pretty=%h")
    full_hash = git_output("log", "-1", "--pretty=%H")
    subject = git_output("log", "-1", "--pretty=%s")
    changed_files = git_output("diff-tree", "--no-commit-id", "--name-only", "-r", full_hash).splitlines()
    files_md = "\n".join(f"- `{f}`" for f in changed_files) if changed_files else "- *(no file changes)*"

    # Deduplicate task IDs while preserving explicit [done #ID] intent
    tasks_to_update: dict[int, bool] = {}
    for flag, tid_str in matches:
        tid = int(tid_str)
        is_done = flag.lower() == "done" or "[done" in commit_msg.lower()
        tasks_to_update[tid] = tasks_to_update.get(tid, False) or is_done

    for task_id, force_done in tasks_to_update.items():
        try:
            task = vikunja_api(base_url, token, "GET", f"/tasks/{task_id}")
            pid = task["project_id"]

            view_id, target_bucket_id, is_done_bucket = find_target_bucket(base_url, token, pid, force_done)

            stage_label = "Done" if is_done_bucket else "Verify"
            comment_body = (
                f"**Git Commit `{short_hash}`** — {subject}\n\n"
                f"**Changed files:**\n{files_md}\n\n"
                f"Card moved to **{stage_label}**."
            )
            vikunja_api(base_url, token, "PUT", f"/tasks/{task_id}/comments", {"comment": comment_body})

            if is_done_bucket:
                task["done"] = True
                vikunja_api(base_url, token, "POST", f"/tasks/{task_id}", task)

            if view_id and target_bucket_id:
                vikunja_api(
                    base_url,
                    token,
                    "POST",
                    f"/projects/{pid}/views/{view_id}/buckets/{target_bucket_id}/tasks",
                    {"task_id": task_id},
                )

            print(f"[vikunja-hook] Updated #{task_id} -> {stage_label} (commit {short_hash})")
        except Exception as exc:
            # Never fail a git commit if Vikunja is temporarily unreachable
            print(f"[vikunja-hook] Warning: failed to update #{task_id}: {exc}")


if __name__ == "__main__":
    main()
