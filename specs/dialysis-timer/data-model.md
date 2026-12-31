---
feature: Dialysis Timer
status: completed
vikunja_refs:
  - Meta: HomeHub Governance#7
---

# Data Model — Dialysis Timer

## Overview
This document defines the SQLite schema, validation rules, and state transitions for the Dialysis Timer backend.

## Database Schema

### Table: `dialysis`

| Column                     | Type      | Constraints                       | Description                                                                 |
|---------------------------|-----------|-----------------------------------|-----------------------------------------------------------------------------|
| `id`                      | INTEGER   | PRIMARY KEY AUTOINCREMENT         | Unique session identifier (surrogate key)                                  |
| `status`                  | TEXT      | NOT NULL                          | Session state: `idle`, `running`, `paused`, or `finished`                  |
| `total_seconds`           | INTEGER   | NOT NULL                          | Remaining Treatment Time (RTT) in seconds                                   |
| `started_at`              | TEXT      | NOT NULL                          | ISO 8601 timestamp when treatment started (`YYYY-MM-DDTHH:MM:SSZ`)         |
| `paused_at`               | TEXT      | NOT NULL                          | ISO 8601 timestamp of last pause, or same as `started_at` if never paused   |
| `accumulated_paused_seconds` | INTEGER   | NOT NULL, DEFAULT 0              | Total time spent in paused state across all pauses                           |

#### Indexes
- None required (single-session design with simple queries)

## Default Values & Constants

### TTT (Total Treatment Time)
```go
const ttt = 11700 // seconds = 3h 15m
```

### Thresholds
```go
const halfTimeThreshold = ttt / 2  // 5850 seconds = 97.5 minutes
const endWarningThreshold   = 900  // seconds = 15 minutes
```

## State Transitions

### State Diagram
```
[Idle] --(Start)--> [Running]
  |                  |
  |                  +--(Pause)--> [Paused] --(Resume)--> [Running]
  |                                              |
  +--(Auto/Reset)----> [Finished] <---+
                                      |
                                      +--(Reset)--> [Idle]
```

### State Definitions

| State     | Condition                                                    | `total_seconds`                     | `started_at`                          | `paused_at`                              | `accumulated_paused_seconds`         | Controls       |
|-----------|--------------------------------------------------------------|-------------------------------------|--------------------------------------|------------------------------------------|--------------------------------------|----------------|
| **Idle**  | User has not started a session                               | `TTT` (11700)                       | Empty string                         | Empty string                              | 0                                    | Enabled        |
| **Running**| Session actively counting down                            | Decrements every second             | Set when Start clicked              | Same as `started_at`                    | 0 (if never paused)                  | Disabled       |
| **Paused** | User clicked Pause while running                           | Paused (frozen at pause point)      | Set when Start clicked              | Current timestamp                        | 0 (first pause), increments after resume | Disabled       |
| **Finished**| Countdown reached zero or elapsed >= TTT                | 0                                   | Set when Start clicked              | May be empty or last pause time         | Accumulated during session           | Disabled, show completion message |

## API Contract

### Endpoint: `/dialysis/api/status` (GET)
**Purpose**: Return current session state  
**Response Format**: JSON object with fields for all timer metrics including Next Event determination and End Warning status.

### Endpoint: `/dialysis/api/start` (POST)
**Purpose**: Initialize a new session  
**Request Body**: JSON or query parameters with hours and minutes.  

**Response**: Updated status JSON

### Endpoint: `/dialysis/api/pause` (POST)
**Purpose**: Pause a running session  
**Response**: Status JSON with `status = "paused"`

### Endpoint: `/dialysis/api/resume` (POST)
**Purpose**: Resume a paused session  
**Response**: Status JSON with `status = "running"`

### Endpoint: `/dialysis/api/reset` (POST)
**Purpose**: Reset to idle state with default TTT  
**Response**: Idle status JSON with `total_seconds = 11700`

## Validation Rules

- V-001: Input hours must be in range [0, 59]
- V-002: Input minutes must be in range [0, 59]  
- V-003: Total duration must be > 0
- V-004: `total_seconds` clamped to maximum TTT (11700) if user enters more
- V-005: Only one session active at any time

## Error Handling

No explicit error codes—backend assumes valid inputs. Future enhancements could add HTTP 400 for invalid input.

## Concurrency & Locking

Single-session design simplifies concurrency—no complex transaction isolation needed. SQLite WAL mode prevents read/write conflicts during polling updates.