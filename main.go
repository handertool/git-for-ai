package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "git-for-ai:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		printUsage(out)
		return nil
	}

	switch args[0] {
	case "checkpoint":
		if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
			printCheckpointUsage(out)
			return nil
		}
		root, err := findRepositoryRoot()
		if err != nil {
			return err
		}
		return runCheckpoint(args[1:], out, root)
	case "branch":
		if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
			printBranchUsage(out)
			return nil
		}
		root, err := findRepositoryRoot()
		if err != nil {
			return err
		}
		return runBranch(args[1:], out, root)
	case "restore":
		if len(args) > 1 && (args[1] == "--help" || args[1] == "-h") {
			printRestoreUsage(out)
			return nil
		}
		root, err := findRepositoryRoot()
		if err != nil {
			return err
		}
		return runRestore(args[1:], out, root)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, `Usage: git-for-ai <command> [options]

Commands:
  checkpoint  Create, list, and compare repository checkpoints
  branch      Create a branch from a checkpoint
  restore     Restore a checkpoint into a new worktree

Run "git-for-ai <command> --help" for command details.`)
}

func printCheckpointUsage(out io.Writer) {
	fmt.Fprintln(out, `Usage: git-for-ai checkpoint <command> [options]

Commands:
  create [--source label] [--session-id id] [--if-changed]  Save current repository state as a checkpoint
  list                                                     List saved checkpoints
  diff                                                     Compare two checkpoints

Use --if-changed to skip creating a checkpoint when the snapshot tree matches its baseline.`)
}

func printBranchUsage(out io.Writer) {
	fmt.Fprintln(out, "Usage: git-for-ai branch <checkpoint-id> <branch-name>")
}

func printRestoreUsage(out io.Writer) {
	fmt.Fprintln(out, "Usage: git-for-ai restore <checkpoint-id> <new-worktree-path>")
}
