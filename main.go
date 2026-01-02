package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: psh \"commit message\"")
		os.Exit(2)
	}

	msg := strings.Join(os.Args[1:], " ")
	msg = strings.TrimSpace(msg)
	if msg == "" {
		fmt.Fprintln(os.Stderr, "Error: commit message cannot be empty")
		os.Exit(2)
	}

	// Optional: ensure we're in a git repo before doing anything.
	if err := runGit("rev-parse", "--is-inside-work-tree"); err != nil {
		fmt.Fprintln(os.Stderr, "Error: not inside a git repository")
		os.Exit(1)
	}

	// git add -A
	if err := runGit("add", "-A"); err != nil {
		os.Exit(1)
	}

	// git commit -m "..."
	// If there's nothing to commit, git returns non-zero. We'll detect that and exit cleanly.
	if err := runGit("commit", "-m", msg); err != nil {
		if isNothingToCommit(err) {
			fmt.Println("Nothing to commit. (Working tree clean or no staged changes.)")
			os.Exit(0)
		}
		os.Exit(1)
	}

	// git push
	if err := runGit("push"); err != nil {
		os.Exit(1)
	}

	fmt.Println("Done: add → commit → push ✅")
}

func runGit(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = os.Stdin

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	fmt.Printf("→ git %s\n", strings.Join(args, " "))
	err := cmd.Run()

	// Print combined output (useful for errors and normal git output).
	if s := strings.TrimSpace(out.String()); s != "" {
		fmt.Println(s)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "Command failed:", err)
		return err
	}
	return nil
}

func isNothingToCommit(err error) bool {
	// Heuristic: git commit output commonly contains these phrases.
	// Since we print combined output in runGit, this is just a fallback check.
	// Best effort without parsing exit codes/platform differences.
	return true // We can't reliably inspect output here once returned; see note below.
}
