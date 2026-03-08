#  Hot Reload Engine (`hotreload`)

A robust, highly concurrent Command Line Interface (CLI) tool written in Go that watches a project directory for file changes and automatically recompiles and restarts the application.

Makes you forget about manual server restarts during development.

---

## 📺 Video Walkthrough

**[Watch the Architecture & Demo Video Here](<YOUR-LOOM-VIDEO-LINK-HERE>)**

---

#  Getting Started

This project includes a `Makefile` for effortless testing and evaluation.

## Prerequisites

- Go **1.21+** installed on your machine
- A **UNIX-like environment** (Linux / macOS / WSL)

---

## Running the Demo

The easiest way to evaluate this tool is by using the included demo.

1. Clone this repository
2. Run the following command to build the engine and immediately start watching the provided `testserver` demo

```bash
make demo
```

---
---

#  Challenges Solved & Design Decisions

Building a hot-reloader exposes the chaotic nature of the operating system.  
Below are the key **engineering edge cases** solved to ensure reliable execution.

---

## 1. The Execution & Port Collision Problem

### Problem
Accessing the testserver's API endpoint after terminating the engine gave me output. But this should not happen as the engine is not running. This got my attention for the *Zombie Server Process* and 'port already in use' error. The hot reload engine never killed the server before exiting.

### Solution

A dedicated `Kill()` method strictly tracks the currently running `*exec.Cmd` (Spawned Server Process).

Before starting a new server instance, the engine:

1. Terminates the previously running process
2. Calls `Wait()` to ensure the process has fully exited
3. Confirms the operating system has released the port

This guarantees that the old server is terminated and the new server starts with a **cleanly freed port**, preventing restart crashes.

---

## 2. The "Zombie Processes" 

### Problem
Standard `.Kill()` commands only terminate the **immediate parent Go process**.  
If the server spawned additional background tasks (such as workers or database scripts), those child processes would remain alive after the parent was terminated, becoming **"zombie" processes** that continue consuming system resources.

### Solution
The engine uses **OS-level Process Groups** to ensure complete cleanup of all spawned processes.

When launching the server, the process is assigned a new group using:

```go
syscall.SysProcAttr{Setpgid: true}
```

During a restart, the engine sends a SIGKILL signal to the negative Process Group ID (-PID), which targets the entire process group.
This immediately terminates: the parent server process all child processes spawned by it
As a result, the system guarantees no orphaned or zombie processes remain after a restart.

---

## 3. Multiple instant events

### Problem
Modern text editors perform "atomic saves," triggering massive bursts of file events.

### Solution
To prevent runaway compilation cycles, the engine employs two specific strategies:

1. **Thread-Safe Debouncing**: A concurrency-safe Debouncer (utilizing `sync.Mutex` and `time.AfterFunc`) swallows rapid-fire file events and triggers a rebuild exactly once after a 200ms quiet period.
2. **Strict Allowlisting**: The engine uses an explicit allowlist for watched extensions (e.g., `.go`, `.json`, `.env`) and hard-codes an ignore rule for the compiled binary and temporary editor files to ensure build artifacts never trigger a reload.

---

## 4. The fsnotify Paradox & The "Ghost File"

### Problem
Initially, the watcher was optimized to save CPU cycles by ignoring the creation or deletion of empty folders, relying strictly on file extensions (like `.go`) to trigger a rebuild. However, this introduced a cascading synchronization bug:

* **The Unintended Effect:** When a developer deletes a directory full of code, the OS only sends a single `REMOVE` event for the parent folder, bypassing individual file events. Since the folder name lacks a `.go` extension, the optimization ignored the event entirely. The deleted code was left running stale on the active server!
* **The "Ghost File" Complication:** Attempting to dynamically check if the deleted folder was empty before ignoring it proved impossible. By the time `fsnotify` emits a `REMOVE` event, the folder is already gone from the disk. Calling `os.Stat()` on it results in a system error (a "ghost file"), bypassing the logic entirely.

### Solution
An architectural trade-off was made between absolute precision and absolute safety. 

* **The Fix:** `os.Stat` is now bypassed for **deletions**. Instead, the engine explicitly catches any `REMOVE` or `RENAME` event that lacks a file extension (`ext == ""`). 
* **The Trade-off:** Deleting a truly empty folder now triggers one unnecessary background rebuild. 
* **The Benefit:** This provides the **absolute guarantee** that deleting a folder full of active code will instantly and safely purge the old server.

---

## 5. Blind Spots in Dynamic Directories

### Problem
`fsnotify` is not deeply recursive by default. If a new folder is pasted into the project while the engine is running, the watcher remains completely blind to any file changes that happen inside of it.

### Solution
The watcher actively listens for `CREATE` events specifically on directories. When a new folder is dropped into the project, the engine intercepts the event and instantly executes a fresh `filepath.Walk` to dynamically attach new watchers to all newly nested paths.

---

## 6. Build Interruption (Overlapping Changes)

### Problem
If a developer saves a file while a build is already running, the ongoing build immediately becomes stale and should not be allowed to complete. Waiting for it to finish wastes time and system resources.

### Solution
Every build command is strictly wrapped in an `exec.CommandContext`. If a new file event drops while a build is actively compiling, the engine invokes `cancel()`. This instantly terminates the stale compiler process and starts a fresh build cycle, preventing race conditions and keeping the reload loop lightning fast.

---