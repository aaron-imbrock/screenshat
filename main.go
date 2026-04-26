package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
	"unicode"
)

func main() {
	// TODO: Define flags with the flag package.
	//   -t string  — ticket number, required, no default
	//   -i int     — poll interval in seconds, default 5
	// After flag.Parse(), check that ticket is non-empty.
	// If missing, print flag.Usage() and os.Exit(1).
	// If intervalSecs < 1, log.Fatalf a clear error.
	var ticket string
	var intervalSecs int
	flag.StringVar(&ticket, "t", "", "ticket number (required)")
	flag.IntVar(&intervalSecs, "i", 5, "poll interval in seconds (minimum 1)")
	flag.Parse()

	// TODO: Call validateTicket(ticket). If it returns an error, log.Fatalf.

	// TODO: Resolve the home directory.
	//   home, err := os.UserHomeDir()
	// Build desktopDir := filepath.Join(home, "Desktop")
	// Use os.Stat to confirm desktopDir exists. If not, log.Fatalf.

	// TODO: Call ensureTicketDir(desktopDir, ticket) to get ticketDir.
	// Log.Fatalf on error.

	// TODO: Call nextSequenceNumber(ticketDir, ticket) to find where to start.
	// Log.Fatalf on error. (Returns 1 for now — stub implemented below.)

	// TODO: Print the startup banner:
	//   fmt.Printf("Watching ~/Desktop for screenshots (ticket: %s, interval: %ds)\n", ...)
	//   fmt.Printf("Target folder: ~/Desktop/tickets/%s/\n", ...)

	// Signal handling and poll loop live in later PRs.
	// For now, just verify the program starts up cleanly and exits.
	interval := time.Duration(intervalSecs) * time.Second

	// Silence "declared and not used" errors while stubs are incomplete.
	_, _, _ = ticket, interval, filepath.Join
	_ = fmt.Sprintf
	_ = log.Fatal
	_ = os.Stat
}

// validateTicket returns an error if ticket is empty or contains characters
// outside [0-9].
//
// Security note: ticket is embedded directly in a file path. Unrestricted input
// allows path traversal — e.g. ticket="../../etc" would escape the target dir.
// Allowlisting safe characters is simpler and safer than trying to blocklist bad ones.
func validateTicket(ticket string) error {
	if ticket == "" {
		return errors.New("Missing ticket number.")
	}
	for _, c := range ticket {
		if !(unicode.IsDigit(c) || unicode.IsLetter(c) || c == '-') {
			return errors.New("Tickets may only contains digits [0 - 9], letters [a-z], or hyphen.")
		}
	}
	return nil
}

// ensureTicketDir creates ~/Desktop/tickets/<ticket>/ (and the tickets/ parent)
// if they do not already exist. Returns the full path to the ticket directory.
func ensureTicketDir(desktopDir, ticket string) (string, error) {
	// TODO: Build the path with filepath.Join(desktopDir, "tickets", ticket)
	// TODO: Create it with os.MkdirAll(path, 0755)
	// TODO: Return the path and any error.
	return "", nil
}

// nextSequenceNumber scans ticketDir for files named <ticket>-NNN.png and
// returns the next unused sequence number. Returns 1 when the folder is empty.
// Full implementation lives in the file-discovery PR.
func nextSequenceNumber(ticketDir, ticket string) (int, error) {
	return 1, nil
}

// poll scans desktopDir for new qualifying PNG files and moves them into ticketDir,
// using *seq as the current counter (incremented per file moved).
// Returns the destination filenames of files moved during this cycle.
// Full implementation lives in the file-discovery PR.
func poll(desktopDir, ticketDir, ticket string, seq *int) ([]string, error) {
	return nil, nil
}

// openFinder opens dir in macOS Finder via `open`. On Linux this fails silently.
// Full implementation lives in the graceful-shutdown PR.
func openFinder(dir string) error {
	return nil
}
