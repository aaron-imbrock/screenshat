# Screenwatcher — Requirements

## Purpose

A CLI tool for macOS that watches `~/Desktop` for new screenshot PNG files and organizes them into ticket-specific folders. Built for use during meetings where screenshots are associated with a support/feature ticket.

## Usage

```
screenwatcher -t <ticket_number> [-i <seconds>]
```

### Flags

| Flag | Required | Default | Description |
|------|----------|---------|-------------|
| `-t` | Yes | — | Ticket number. Used as folder name and file prefix. |
| `-i` | No | `5` | Poll interval in seconds. Minimum value: 1. |

## Behavior

### On Start

1. Validate that `-t` was provided and `-i` is at least 1.
2. Resolve the user's home directory.
3. Verify `~/Desktop` exists.
4. Create `~/Desktop/tickets/<ticket>/` if it doesn't already exist (including the `tickets` parent).
5. Scan the ticket folder for existing files matching the pattern `<ticket>-NNN.png` to determine the next sequence number (persistent numbering across sessions).
6. Log that the watcher has started, showing the ticket number, target folder, and poll interval.
7. Begin the poll loop.

### Each Poll Cycle

1. Read the contents of `~/Desktop` (non-recursive, top level only).
2. For each file, check all of the following:
   - It is a regular file (not a directory or symlink).
   - Its name ends with `.png` (case-insensitive).
   - Its name does **not** start with `.` (hidden files).
   - Its modification time (`mtime`) is within the last 60 seconds.
3. For each qualifying file:
   - Move it to `~/Desktop/tickets/<ticket>/<ticket>-NNN.png` where `NNN` is the next sequence number, zero-padded to 3 digits.
   - Increment the sequence counter.
   - Log the move to stdout (destination filename only — original name is discarded).
4. Wait for the configured interval before the next cycle.

### On Shutdown (SIGINT / Ctrl+C)

1. Stop the poll loop gracefully (finish any in-progress cycle).
2. Print a session summary:
   - Total number of files moved during this session.
   - List of all destination filenames.
3. Open the ticket folder in Finder by running `open <folder_path>`. This will fail silently on non-macOS systems.
4. Exit with code 0.

## File Naming

- Pattern: `<ticket>-NNN.png`
- `NNN` is a zero-padded 3-digit sequence number (001, 002, ..., 999).
- Numbering is **persistent** — if a previous session left `123456-005.png` in the folder, the next session starts at `123456-006.png`.
- The original macOS screenshot filename is not preserved anywhere.

## Directory Structure

```
~/Desktop/
├── Screenshot 2026-04-25 at 10.30.00.png   <-- watched (source)
└── tickets/
    └── 123456/                              <-- created by tool
        ├── 123456-001.png
        ├── 123456-002.png
        └── 123456-003.png
```

## Constraints

- **Go standard library only.** No third-party dependencies.
- **Target platform:** macOS. Developed on Linux (Debian 13).
- The `open` command (used to launch Finder) is macOS-specific. On Linux it will fail; this is acceptable and should not crash the program.

## Edge Cases to Handle

- Ticket folder already exists with files from a previous session.
- No qualifying files found during a poll cycle (just continue silently).
- The Desktop directory doesn't exist (exit with an error).
- The `-t` flag is missing (exit with usage message).
- Multiple qualifying files found in a single poll cycle (move all of them).
- File disappears between directory listing and move attempt (log a warning, continue).

## Security & Supply Chain

This tool is developed at a cloud security company. Even for small internal tools, the following are expected for any code that runs on company machines or gets shared with coworkers.

### Supply Chain (Why This Is Already in Good Shape)

- **Standard library only.** This project has zero third-party dependencies, which eliminates the most common supply chain attack vector in Go (compromised modules). This is a meaningful security advantage and should be preserved.
- **go.sum is still relevant.** Even with no external deps, `go.sum` will exist and should be committed. It pins the Go standard library version used for the build.
- **Module proxy and checksum database.** Go's default `GOPROXY` and `GONOSUMCHECK` settings provide verification. Since we have no deps, this is mostly informational, but understand how it works in case deps are added later.

### SBOM (Software Bill of Materials)

- An SBOM should be generated and included in the repo or build artifacts. Many companies (especially in cloud security) require this for any internally distributed tool.
- Go makes this easy: `go version -m <binary>` extracts embedded module info from a compiled binary. For a formal SBOM, use `cyclonedx-gomod` or `syft` to produce a CycloneDX or SPDX document at build time.
- Even though our dependency list is "just the standard library," having a generated SBOM proves that claim to anyone reviewing the tool.

### Reproducible Builds

- Build with `go build -trimpath` to strip local filesystem paths from the binary. This prevents leaking usernames, directory structures, or other machine-specific info.
- Pin the Go version in `go.mod` and document the exact build command.
- Consider a `Makefile` or build script so anyone can reproduce the exact same binary.

### Code Signing (macOS Distribution)

- Unsigned binaries on macOS will trigger Gatekeeper warnings ("this app is from an unidentified developer"). Coworkers would need to manually allow it in System Preferences.
- For internal distribution, the binary can be ad-hoc signed with `codesign -s - screenwatcher` to reduce friction, though this doesn't provide identity verification.
- For wider distribution, a proper Apple Developer ID or company signing certificate is needed.

### Security Review Considerations

- **`exec.Command("open", ...)`**: This shells out to a subprocess. Security reviewers may flag this. Mitigations: the path argument is constructed entirely from user-provided flags and hardcoded path components (no user-controlled format strings), and `open` is a standard macOS utility. Document this decision.
- **File permissions**: Ticket folders are created with `0755`. Files are moved (renamed), so they retain their original permissions. This is appropriate for user-local screenshots.
- **Path traversal**: The `-t` flag value is used directly in a file path. Validate that it contains only alphanumeric characters and hyphens to prevent directory traversal (e.g., someone passing `../../etc` as a ticket number).
- **No secrets or credentials** are involved in this tool, which keeps the threat surface small.

### Repo Hygiene for Sharing

- Include a `LICENSE` file. For internal company tools, check with your team — it may be proprietary/internal-only, or the company may prefer Apache 2.0 or MIT for internal open source.
- Include a `.gitignore` that excludes the compiled binary, any IDE files, and OS-specific junk (`.DS_Store`).
- Do not commit test screenshots or any files that could contain sensitive screen content.
- A `README.md` with build instructions, usage, and the security decisions above makes it easy for coworkers to evaluate and trust the tool.

### Vulnerability Scanning

- Run `govulncheck ./...` before sharing. It checks your code (including stdlib usage) against Go's vulnerability database.
- Even with no third-party deps, stdlib vulnerabilities exist. `govulncheck` catches them.
- This should be part of CI if the repo moves to a shared pipeline.

## Example Session

```
$ screenwatcher -t 123456
Watching ~/Desktop for screenshots (ticket: 123456, interval: 5s)
Target folder: ~/Desktop/tickets/123456/

Moved -> 123456-001.png
Moved -> 123456-002.png
Moved -> 123456-003.png
^C

Session summary:
  Files moved: 3
  - 123456-001.png
  - 123456-002.png
  - 123456-003.png

Opening folder in Finder...
```
