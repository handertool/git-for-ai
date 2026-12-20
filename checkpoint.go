package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const checkpointRefPrefix = "refs/git-for-ai/checkpoints/"
const unattributedSessionID = "unattributed"
const unknownBranch = "unknown"

var sourceLabelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func runCheckpoint(args []string, out io.Writer, root string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printCheckpointUsage(out)
		return nil
	}

	switch args[0] {
	case "create":
		flags := flag.NewFlagSet("checkpoint create", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		source := flags.String("source", "manual", "checkpoint source")
		sessionID := flags.String("session-id", "", "stable AI session identifier")
		ifChanged := flags.Bool("if-changed", false, "create a checkpoint only when repository content differs from its baseline")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("unexpected argument %q", flags.Arg(0))
		}
		var id string
		created := true
		var err error
		if *ifChanged {
			id, created, err = createCheckpointIfChanged(root, *source, *sessionID)
		} else {
			id, err = createCheckpoint(root, *source, *sessionID)
		}
		if err != nil {
			return err
		}
		if !created {
			_, err = fmt.Fprintln(out, "Repository unchanged; no checkpoint created.")
			return err
		}
		_, err = fmt.Fprintln(out, id)
		return err
	case "list":
		if len(args) != 1 {
			return errors.New("usage: git-for-ai checkpoint list")
		}
		return listCheckpoints(root, out)
	case "diff":
		if len(args) != 3 {
			return errors.New("usage: git-for-ai checkpoint diff <first-id> <second-id>")
		}
		first, err := resolveCheckpoint(root, args[1])
		if err != nil {
			return err
		}
		second, err := resolveCheckpoint(root, args[2])
		if err != nil {
			return err
		}
		output, err := gitOutputAt(root, nil, "diff", "--no-ext-diff", "--no-color", first, second)
		if err != nil {
			return err
		}
		_, err = out.Write(output)
		return err
	default:
		return fmt.Errorf("unknown checkpoint command %q", args[0])
	}
}

func createCheckpoint(root, source, sessionID string) (string, error) {
	source, err := validateCheckpointMetadata(source, sessionID)
	if err != nil {
		return "", err
	}

	branch, err := checkpointBranch(root)
	if err != nil {
		return "", err
	}
	tree, headCommit, hasHead, err := snapshotTree(root)
	if err != nil {
		return "", err
	}
	return writeCheckpoint(root, source, sessionID, branch, tree, headCommit, hasHead)
}

func createCheckpointIfChanged(root, source, sessionID string) (string, bool, error) {
	source, err := validateCheckpointMetadata(source, sessionID)
	if err != nil {
		return "", false, err
	}
	branch, err := checkpointBranch(root)
	if err != nil {
		return "", false, err
	}
	tree, headCommit, hasHead, err := snapshotTree(root)
	if err != nil {
		return "", false, err
	}
	baseline, err := checkpointBaseline(root, sessionID, headCommit, hasHead)
	if err != nil {
		return "", false, err
	}
	if tree == baseline {
		return "", false, nil
	}
	id, err := writeCheckpoint(root, source, sessionID, branch, tree, headCommit, hasHead)
	return id, err == nil, err
}

func validateCheckpointMetadata(source, sessionID string) (string, error) {
	source = strings.TrimSpace(source)
	if !sourceLabelPattern.MatchString(source) {
		return "", errors.New("source must be 1-64 letters, numbers, dots, underscores, or hyphens")
	}
	if strings.IndexFunc(sessionID, unicode.IsControl) >= 0 {
		return "", errors.New("session ID must not contain control characters")
	}
	return source, nil
}

func snapshotTree(root string) (tree, headCommit string, hasHead bool, err error) {
	tempIndex, err := os.CreateTemp("", "git-for-ai-index-*")
	if err != nil {
		return "", "", false, fmt.Errorf("create temporary index: %w", err)
	}
	indexPath := tempIndex.Name()
	if err := tempIndex.Close(); err != nil {
		os.Remove(indexPath)
		return "", "", false, fmt.Errorf("close temporary index: %w", err)
	}
	if err := os.Remove(indexPath); err != nil {
		return "", "", false, fmt.Errorf("prepare temporary index: %w", err)
	}
	defer os.Remove(indexPath)
	defer os.Remove(indexPath + ".lock")

	indexEnv := environmentWith("GIT_INDEX_FILE", indexPath)
	headOutput, headErr := gitOutputAt(root, nil, "rev-parse", "--verify", "HEAD")
	hasHead = headErr == nil
	if !hasHead {
		if _, err := gitOutputAt(root, nil, "symbolic-ref", "-q", "HEAD"); err != nil {
			return "", "", false, fmt.Errorf("resolve current commit: %w", headErr)
		}
	} else {
		headCommit = strings.TrimSpace(string(headOutput))
	}

	readTreeArgs := []string{"read-tree", "--empty"}
	if hasHead {
		readTreeArgs = []string{"read-tree", headCommit}
	}
	if _, err := gitOutputAt(root, indexEnv, readTreeArgs...); err != nil {
		return "", "", false, err
	}
	if _, err := gitOutputAt(root, indexEnv, "add", "--all", "--", "."); err != nil {
		return "", "", false, err
	}
	treeOutput, err := gitOutputAt(root, indexEnv, "write-tree")
	if err != nil {
		return "", "", false, err
	}
	return strings.TrimSpace(string(treeOutput)), headCommit, hasHead, nil
}

func checkpointBaseline(root, sessionID, headCommit string, hasHead bool) (string, error) {
	sessionKey := sessionID
	if sessionKey == "" {
		sessionKey = unattributedSessionID
	}
	checkpointTree, found, err := latestSessionCheckpointTree(root, sessionKey)
	if err != nil {
		return "", err
	}
	if found {
		return checkpointTree, nil
	}
	if hasHead {
		output, err := gitOutputAt(root, nil, "rev-parse", "--verify", headCommit+"^{tree}")
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(output)), nil
	}
	output, err := gitOutputAtWithInput(root, nil, nil, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func latestSessionCheckpointTree(root, sessionID string) (string, bool, error) {
	output, err := gitOutputAt(root, nil, "for-each-ref", "--sort=refname", "--format=%(refname:strip=3)%09%(objectname)", checkpointRefPrefix)
	if err != nil {
		return "", false, err
	}
	latestID, latestCommit := "", ""
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 || !checkpointIDPattern.MatchString(fields[0]) {
			return "", false, fmt.Errorf("invalid checkpoint ref output %q", line)
		}
		metadata, err := gitOutputAt(root, nil, "show", "-s", "--format=%B", fields[1])
		if err != nil {
			return "", false, err
		}
		_, entrySession := checkpointBranchAndSession(string(metadata))
		if entrySession == sessionID && fields[0] > latestID {
			latestID, latestCommit = fields[0], fields[1]
		}
	}
	if latestCommit == "" {
		return "", false, nil
	}
	tree, err := gitOutputAt(root, nil, "rev-parse", "--verify", latestCommit+"^{tree}")
	if err != nil {
		return "", false, err
	}
	return strings.TrimSpace(string(tree)), true, nil
}

func writeCheckpoint(root, source, sessionID, branch, tree, headCommit string, hasHead bool) (string, error) {
	id, err := newCheckpointID()
	if err != nil {
		return "", err
	}
	message := fmt.Sprintf("Git for AI checkpoint\n\nID: %s\nSource: %s\nBranch: %s\n", id, source, branch)
	if sessionID != "" {
		message += "Session-ID: " + sessionID + "\n"
	}
	commitArgs := []string{"-c", "user.name=Git for AI", "-c", "user.email=git-for-ai@localhost", "commit-tree", tree}
	if hasHead {
		commitArgs = append(commitArgs, "-p", headCommit)
	}
	commitOutput, err := gitOutputAtWithInput(root, nil, []byte(message), commitArgs...)
	if err != nil {
		return "", err
	}

	ref := checkpointRefPrefix + id
	if _, err := gitOutputAt(root, nil, "update-ref", ref, strings.TrimSpace(string(commitOutput))); err != nil {
		return "", err
	}
	return id, nil
}

func checkpointBranch(root string) (string, error) {
	branch, err := gitOutputAt(root, nil, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err == nil {
		return strings.TrimSpace(string(branch)), nil
	}

	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
		return "", fmt.Errorf("resolve current branch: %w", err)
	}

	head, err := gitOutputAt(root, nil, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("resolve detached HEAD: %w", err)
	}
	return "detached HEAD " + strings.TrimSpace(string(head)), nil
}

type checkpointListEntry struct {
	branch    string
	sessionID string
	id        string
	created   string
	source    string
}

func checkpointBranchAndSession(message string) (string, string) {
	branch, sessionID := "", ""
	for _, line := range strings.Split(strings.TrimRight(message, "\n"), "\n") {
		if strings.HasPrefix(line, "Branch: ") {
			branch = strings.TrimPrefix(line, "Branch: ")
		} else if strings.HasPrefix(line, "Session-ID: ") {
			sessionID = strings.TrimPrefix(line, "Session-ID: ")
		}
	}
	if branch == "" {
		branch = unknownBranch
	}
	if sessionID == "" {
		sessionID = unattributedSessionID
	}
	return branch, sessionID
}

func listCheckpoints(root string, out io.Writer) error {
	output, err := gitOutputAt(root, nil, "for-each-ref", "--sort=refname", "--format=%(refname:strip=3)%09%(objectname)", checkpointRefPrefix)
	if err != nil {
		return err
	}
	if len(output) == 0 {
		_, err := fmt.Fprintln(out, "No checkpoints.")
		return err
	}

	entries := make([]checkpointListEntry, 0)
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 {
			return fmt.Errorf("invalid checkpoint ref output %q", line)
		}
		if !checkpointIDPattern.MatchString(fields[0]) {
			return fmt.Errorf("invalid checkpoint ID in ref: %q", fields[0])
		}
		metadata, err := gitOutputAt(root, nil, "show", "-s", "--format=%ct%x09%B", fields[1])
		if err != nil {
			return err
		}
		parts := strings.SplitN(string(metadata), "\t", 2)
		if len(parts) != 2 {
			return fmt.Errorf("checkpoint %q has invalid metadata", fields[0])
		}
		createdUnix, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil {
			return fmt.Errorf("checkpoint %q has invalid timestamp: %w", fields[0], err)
		}
		source := ""
		for _, messageLine := range strings.Split(strings.TrimRight(parts[1], "\n"), "\n") {
			if strings.HasPrefix(messageLine, "Source: ") {
				source = strings.TrimPrefix(messageLine, "Source: ")
			}
		}
		if source == "" {
			return fmt.Errorf("checkpoint %q is missing source metadata", fields[0])
		}
		branch, sessionID := checkpointBranchAndSession(parts[1])
		entries = append(entries, checkpointListEntry{
			branch:    branch,
			sessionID: sessionID,
			id:        fields[0],
			created:   time.Unix(createdUnix, 0).UTC().Format(time.RFC3339),
			source:    source,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].branch != entries[j].branch {
			return entries[i].branch < entries[j].branch
		}
		if entries[i].sessionID != entries[j].sessionID {
			return entries[i].sessionID < entries[j].sessionID
		}
		return entries[i].id < entries[j].id
	})

	if _, err := fmt.Fprintln(out, "BRANCH\tSESSION\tID\tCREATED\tSOURCE"); err != nil {
		return err
	}
	for _, entry := range entries {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\n", entry.branch, entry.sessionID, entry.id, entry.created, entry.source); err != nil {
			return err
		}
	}
	return nil
}

var checkpointIDPattern = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[0-9a-f]{12}$`)

func resolveCheckpoint(root, id string) (string, error) {
	if !checkpointIDPattern.MatchString(id) {
		return "", fmt.Errorf("invalid checkpoint ID %q", id)
	}
	ref := checkpointRefPrefix + id
	output, err := gitOutputAt(root, nil, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
			return "", fmt.Errorf("checkpoint %q not found", id)
		}
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func runBranch(args []string, out io.Writer, root string) error {
	if len(args) != 2 {
		return errors.New("usage: git-for-ai branch <checkpoint-id> <branch-name>")
	}
	commit, err := resolveCheckpoint(root, args[0])
	if err != nil {
		return err
	}
	if _, err := gitOutputAt(root, nil, "check-ref-format", "--branch", args[1]); err != nil {
		return fmt.Errorf("invalid branch name %q: %w", args[1], err)
	}
	if _, err := gitOutputAt(root, nil, "branch", "--", args[1], commit); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, args[1])
	return err
}

func runRestore(args []string, out io.Writer, root string) error {
	if len(args) != 2 {
		return errors.New("usage: git-for-ai restore <checkpoint-id> <new-worktree-path>")
	}
	commit, err := resolveCheckpoint(root, args[0])
	if err != nil {
		return err
	}
	destination := args[1]
	if !filepath.IsAbs(destination) {
		destination = filepath.Join(root, destination)
	}
	destination, err = filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve worktree path: %w", err)
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("restore destination %q already exists", destination)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect restore destination: %w", err)
	}
	if _, err := gitOutputAt(root, nil, "worktree", "add", "--detach", destination, commit); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, destination)
	return err
}

func newCheckpointID() (string, error) {
	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate checkpoint ID: %w", err)
	}
	timestamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	return timestamp + "-" + hex.EncodeToString(random), nil
}

func gitOutputAtWithInput(root string, env []string, input []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return output, nil
}
