package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpListsTopLevelCommands(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go-for-ai help failed: %v\n%s", err, output)
	}

	for _, command := range []string{"checkpoint", "branch", "restore"} {
		if !strings.Contains(string(output), command) {
			t.Errorf("help output does not list %q:\n%s", command, output)
		}
	}
}

func TestCheckpointHelpDocumentsConditionalCapture(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "checkpoint", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("checkpoint help failed: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "--if-changed") {
		t.Fatalf("checkpoint help does not describe conditional capture:\n%s", output)
	}
}

func TestCheckpointCreateRejectsNonGitDirectory(t *testing.T) {
	binary := buildCLI(t)

	cmd := exec.Command(binary, "checkpoint", "create")
	cmd.Dir = t.TempDir()
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected command to reject a non-Git directory, got:\n%s", output)
	}
	if !strings.Contains(string(output), "not a Git working tree") {
		t.Fatalf("expected Git working tree error, got:\n%s", output)
	}
	if !strings.Contains(string(output), "fatal:") {
		t.Fatalf("expected underlying Git diagnostic, got:\n%s", output)
	}
}

func TestCheckpointCreateSnapshotsChangesWithoutChangingRepository(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	runGit(t, root, "config", "user.name", "Test User")
	runGit(t, root, "config", "user.email", "test@example.invalid")
	writeTestFile(t, root, ".gitignore", "ignored.txt\n")
	writeTestFile(t, root, "tracked.txt", "original\n")
	runGit(t, root, "add", ".gitignore", "tracked.txt")
	runGit(t, root, "commit", "-qm", "initial")

	writeTestFile(t, root, "tracked.txt", "working tree change\n")
	writeTestFile(t, root, "staged.txt", "staged change\n")
	runGit(t, root, "add", "staged.txt")
	writeTestFile(t, root, "untracked.txt", "untracked change\n")
	writeTestFile(t, root, "ignored.txt", "ignored change\n")

	branchBefore := runGit(t, root, "symbolic-ref", "--short", "HEAD")
	indexBefore := runGit(t, root, "write-tree")
	statusBefore := runGit(t, root, "status", "--porcelain")
	binary := buildCLI(t)
	cmd := exec.Command(binary, "checkpoint", "create")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("checkpoint create failed: %v\n%s", err, output)
	}

	id := strings.TrimSpace(string(output))
	if id == "" {
		t.Fatal("checkpoint create returned an empty ID")
	}
	ref := "refs/git-for-ai/checkpoints/" + id
	runGit(t, root, "rev-parse", "--verify", ref+"^{commit}")
	assertGitFile(t, root, ref+":tracked.txt", "working tree change\n")
	assertGitFile(t, root, ref+":staged.txt", "staged change\n")
	assertGitFile(t, root, ref+":untracked.txt", "untracked change\n")
	if output, err := exec.Command("git", "-C", root, "cat-file", "-e", ref+":ignored.txt").CombinedOutput(); err == nil {
		t.Fatalf("ignored file was included in checkpoint: %s", output)
	}

	if got := runGit(t, root, "symbolic-ref", "--short", "HEAD"); got != branchBefore {
		t.Fatalf("active branch changed from %q to %q", branchBefore, got)
	}
	if got := runGit(t, root, "write-tree"); got != indexBefore {
		t.Fatalf("index tree changed from %q to %q", indexBefore, got)
	}
	if got := runGit(t, root, "status", "--porcelain"); got != statusBefore {
		t.Fatalf("working tree status changed:\n before: %q\n after:  %q", statusBefore, got)
	}
}

func TestCheckpointCreateRejectsSourceLabelsThatBreakListOutput(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	cmd := exec.Command(binary, "checkpoint", "create", "--source", "copilot\tunexpected")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "source must be") {
		t.Fatalf("expected unsafe source label to be rejected, err=%v output=%s", err, output)
	}
	if got := runCLI(t, binary, root, "checkpoint", "list"); got != "No checkpoints.\n" {
		t.Fatalf("rejected source label created a checkpoint:\n%s", got)
	}
}

func TestCheckpointCreateRecordsOriginBranchAndSessionID(t *testing.T) {
	root := newCommittedTestRepository(t)
	branch := runGit(t, root, "symbolic-ref", "--short", "HEAD")
	binary := buildCLI(t)
	id := strings.TrimSpace(runCLI(t, binary, root, "checkpoint", "create", "--session-id", "session-42"))

	metadata := runGit(t, root, "show", "-s", "--format=%B", "refs/git-for-ai/checkpoints/"+id)
	for _, field := range []string{"Branch: " + branch, "Session-ID: session-42"} {
		if !strings.Contains(metadata, field) {
			t.Errorf("checkpoint metadata is missing %q:\n%s", field, metadata)
		}
	}
}

func TestCheckpointCreateRejectsSessionIDsWithControlCharacters(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	cmd := exec.Command(binary, "checkpoint", "create", "--session-id", "session\nforged")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "session ID must not contain control characters") {
		t.Fatalf("expected control characters in session ID to be rejected, err=%v output=%s", err, output)
	}
	if got := runCLI(t, binary, root, "checkpoint", "list"); got != "No checkpoints.\n" {
		t.Fatalf("rejected session ID created a checkpoint:\n%s", got)
	}
}

func TestCheckpointCreateIfChangedSkipsRepositoryMatchingHead(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)

	output := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	if output != "Repository unchanged; no checkpoint created.\n" {
		t.Fatalf("unchanged repository output = %q", output)
	}
	if got := runCLI(t, binary, root, "checkpoint", "list"); got != "No checkpoints.\n" {
		t.Fatalf("unchanged repository created a checkpoint:\n%s", got)
	}
}

func TestCheckpointCreateIfChangedCapturesChangedTreeOnce(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	writeTestFile(t, root, "tracked.txt", "completed response state\n")

	firstOutput := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	firstID := strings.TrimSpace(firstOutput)
	if !checkpointIDPattern.MatchString(firstID) {
		t.Fatalf("changed repository returned checkpoint ID %q", firstID)
	}
	metadata := runGit(t, root, "show", "-s", "--format=%B", "refs/git-for-ai/checkpoints/"+firstID)
	for _, field := range []string{"Source: automatic", "Session-ID: session-42"} {
		if !strings.Contains(metadata, field) {
			t.Errorf("checkpoint metadata is missing %q:\n%s", field, metadata)
		}
	}

	output := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	if output != "Repository unchanged; no checkpoint created.\n" {
		t.Fatalf("duplicate unchanged response output = %q", output)
	}
	list := runCLI(t, binary, root, "checkpoint", "list")
	if strings.Count(list, firstID) != 1 {
		t.Fatalf("unchanged second response created another checkpoint:\n%s", list)
	}
}

func TestCheckpointCreateIfChangedUsesManualCheckpointAsBaseline(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	manualID := createTestCheckpointWithSession(t, binary, root, "manual baseline\n", "session-42")

	output := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	if output != "Repository unchanged; no checkpoint created.\n" {
		t.Fatalf("unchanged response after manual checkpoint output = %q", output)
	}
	list := runCLI(t, binary, root, "checkpoint", "list")
	if strings.Count(list, manualID) != 1 {
		t.Fatalf("automatic no-op changed the manual checkpoint history:\n%s", list)
	}
}

func TestCheckpointCreateIfChangedIgnoresBranchOnlyChange(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	checkpointID := createTestCheckpointWithSession(t, binary, root, "checkpoint state\n", "session-42")
	checkpointCommit := runGit(t, root, "rev-parse", "refs/git-for-ai/checkpoints/"+checkpointID)
	runGit(t, root, "branch", "same-state", checkpointCommit)
	runGit(t, root, "checkout", "-f", "-q", "same-state")

	output := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	if output != "Repository unchanged; no checkpoint created.\n" {
		t.Fatalf("branch-only change output = %q", output)
	}
	list := runCLI(t, binary, root, "checkpoint", "list")
	if strings.Count(list, checkpointID) != 1 {
		t.Fatalf("branch-only change created another checkpoint:\n%s", list)
	}
}

func TestCheckpointCreateIfChangedIgnoresBranchRenameWithUnchangedTree(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	checkpointID := createTestCheckpointWithSession(t, binary, root, "checkpoint state\n", "session-42")
	runGit(t, root, "branch", "-m", "renamed")

	output := runCLI(t, binary, root, "checkpoint", "create", "--if-changed", "--source", "automatic", "--session-id", "session-42")
	if output != "Repository unchanged; no checkpoint created.\n" {
		t.Fatalf("branch rename with unchanged tree output = %q", output)
	}
	list := runCLI(t, binary, root, "checkpoint", "list")
	if strings.Count(list, checkpointID) != 1 {
		t.Fatalf("branch rename with unchanged tree created another checkpoint:\n%s", list)
	}
}

func TestCheckpointListDisplaysUnattributedSession(t *testing.T) {
	root := newCommittedTestRepository(t)
	branch := runGit(t, root, "symbolic-ref", "--short", "HEAD")
	binary := buildCLI(t)
	id := createTestCheckpoint(t, binary, root, "manual checkpoint\n")

	list := runCLI(t, binary, root, "checkpoint", "list")
	if !strings.Contains(list, branch+"\tunattributed\t"+id+"\t") {
		t.Fatalf("checkpoint list does not show the branch and unattributed session:\n%s", list)
	}
}

func TestCheckpointCreateLabelsDetachedHeadWithShortCommitID(t *testing.T) {
	root := newCommittedTestRepository(t)
	runGit(t, root, "checkout", "--detach", "-q", "HEAD")
	shortCommit := runGit(t, root, "rev-parse", "--short", "HEAD")
	binary := buildCLI(t)
	id := createTestCheckpoint(t, binary, root, "detached checkpoint\n")

	metadata := runGit(t, root, "show", "-s", "--format=%B", "refs/git-for-ai/checkpoints/"+id)
	if !strings.Contains(metadata, "Branch: detached HEAD "+shortCommit) {
		t.Fatalf("detached checkpoint metadata does not identify its commit:\n%s", metadata)
	}
}

func TestCheckpointKeepsOriginBranchAfterRename(t *testing.T) {
	root := newCommittedTestRepository(t)
	runGit(t, root, "branch", "-m", "origin")
	binary := buildCLI(t)
	first := createTestCheckpointWithSession(t, binary, root, "first session state\n", "session-1")

	runGit(t, root, "branch", "-m", "renamed")
	second := createTestCheckpointWithSession(t, binary, root, "renamed branch state\n", "session-2")
	list := runCLI(t, binary, root, "checkpoint", "list")

	if !strings.Contains(list, "origin\tsession-1\t"+first+"\t") {
		t.Fatalf("rename changed or lost the checkpoint's origin branch:\n%s", list)
	}
	if !strings.Contains(list, "renamed\tsession-2\t"+second+"\t") {
		t.Fatalf("new checkpoint did not record the renamed branch:\n%s", list)
	}
}

func TestCheckpointKeepsOriginBranchAfterDeletion(t *testing.T) {
	root := newCommittedTestRepository(t)
	runGit(t, root, "branch", "-m", "deleted")
	binary := buildCLI(t)
	id := createTestCheckpoint(t, binary, root, "branch to delete\n")
	runGit(t, root, "branch", "survivor")
	runGit(t, root, "checkout", "-q", "survivor")
	runGit(t, root, "branch", "-D", "deleted")

	list := runCLI(t, binary, root, "checkpoint", "list")
	if !strings.Contains(list, "deleted\tunattributed\t"+id+"\t") {
		t.Fatalf("deleting the source branch changed or lost checkpoint history:\n%s", list)
	}
}

func TestCheckpointListGroupsByBranchAndSessionChronologically(t *testing.T) {
	root := newCommittedTestRepository(t)
	runGit(t, root, "branch", "-m", "zeta")
	binary := buildCLI(t)
	zetaSessionZFirst := createTestCheckpointWithSession(t, binary, root, "zeta session z first\n", "session-z")
	zetaSessionA := createTestCheckpointWithSession(t, binary, root, "zeta session a\n", "session-a")
	zetaSessionZSecond := createTestCheckpointWithSession(t, binary, root, "zeta session z second\n", "session-z")

	runGit(t, root, "branch", "alpha")
	runGit(t, root, "checkout", "-q", "alpha")
	alphaSession := createTestCheckpointWithSession(t, binary, root, "alpha session\n", "session-c")

	list := runCLI(t, binary, root, "checkpoint", "list")
	orderedRows := []string{
		"alpha\tsession-c\t" + alphaSession + "\t",
		"zeta\tsession-a\t" + zetaSessionA + "\t",
		"zeta\tsession-z\t" + zetaSessionZFirst + "\t",
		"zeta\tsession-z\t" + zetaSessionZSecond + "\t",
	}
	lastPosition := -1
	for _, row := range orderedRows {
		position := strings.Index(list, row)
		if position < 0 || position <= lastPosition {
			t.Fatalf("checkpoint list is not grouped by branch/session and chronological within session; missing or misordered %q:\n%s", row, list)
		}
		lastPosition = position
	}
}

func TestCheckpointListAndDiffShowChronologicalSnapshots(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	first := createTestCheckpoint(t, binary, root, "first iteration\n")
	second := createTestCheckpoint(t, binary, root, "second iteration\n")

	list := runCLI(t, binary, root, "checkpoint", "list")
	firstAt, secondAt := strings.Index(list, first), strings.Index(list, second)
	if firstAt < 0 || secondAt < 0 || firstAt >= secondAt {
		t.Fatalf("checkpoint list is missing IDs or not chronological:\n%s", list)
	}

	diff := runCLI(t, binary, root, "checkpoint", "diff", first, second)
	if !strings.Contains(diff, "-first iteration") || !strings.Contains(diff, "+second iteration") {
		t.Fatalf("checkpoint diff does not show the selected snapshots:\n%s", diff)
	}
}

func TestBranchFromCheckpointDoesNotSwitchCurrentBranch(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	checkpoint := createTestCheckpoint(t, binary, root, "saved iteration\n")
	branchBefore := runGit(t, root, "symbolic-ref", "--short", "HEAD")

	runCLI(t, binary, root, "branch", checkpoint, "saved-iteration")

	if got := runGit(t, root, "symbolic-ref", "--short", "HEAD"); got != branchBefore {
		t.Fatalf("branch command switched the active branch from %q to %q", branchBefore, got)
	}
	if got := runGit(t, root, "rev-parse", "refs/heads/saved-iteration"); got != runGit(t, root, "rev-parse", "refs/git-for-ai/checkpoints/"+checkpoint) {
		t.Fatalf("new branch does not point at checkpoint: %s", got)
	}
}

func TestRestoreUsesNewWorktreeAndPreservesCurrentWork(t *testing.T) {
	root := newCommittedTestRepository(t)
	binary := buildCLI(t)
	checkpoint := createTestCheckpoint(t, binary, root, "saved iteration\n")
	writeTestFile(t, root, "tracked.txt", "later iteration\n")
	branchBefore := runGit(t, root, "symbolic-ref", "--short", "HEAD")
	restorePath := filepath.Join(t.TempDir(), "restored")

	runCLI(t, binary, root, "restore", checkpoint, restorePath)

	if got, err := os.ReadFile(filepath.Join(restorePath, "tracked.txt")); err != nil || string(got) != "saved iteration\n" {
		t.Fatalf("restored worktree has %q, err=%v; want saved iteration", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "tracked.txt")); err != nil || string(got) != "later iteration\n" {
		t.Fatalf("current worktree has %q, err=%v; want later iteration", got, err)
	}
	if got := runGit(t, root, "symbolic-ref", "--short", "HEAD"); got != branchBefore {
		t.Fatalf("restore changed active branch from %q to %q", branchBefore, got)
	}
	if !strings.Contains(runCLI(t, binary, root, "checkpoint", "list"), checkpoint) {
		t.Fatal("restore removed the source checkpoint")
	}

	existingPath := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(existingPath, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, existingPath, "keep.txt", "keep\n")
	restore := exec.Command(binary, "restore", checkpoint, existingPath)
	restore.Dir = root
	output, err := restore.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "already exists") {
		t.Fatalf("restore should reject an existing destination, err=%v output=%s", err, output)
	}
	if got, err := os.ReadFile(filepath.Join(existingPath, "keep.txt")); err != nil || string(got) != "keep\n" {
		t.Fatalf("existing destination was changed: %q, err=%v", got, err)
	}
}

func TestResolveCheckpointDoesNotHideGitErrorsAsMissingCheckpoint(t *testing.T) {
	id := "20260101T000000.000000000Z-0123456789ab"
	_, err := resolveCheckpoint(t.TempDir(), id)
	if err == nil || strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected Git repository error, got %v", err)
	}
}

func buildCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "git-for-ai")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building CLI failed: %v\n%s", err, output)
	}
	return binary
}

func newCommittedTestRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	runGit(t, root, "config", "user.name", "Test User")
	runGit(t, root, "config", "user.email", "test@example.invalid")
	writeTestFile(t, root, "tracked.txt", "initial\n")
	runGit(t, root, "add", "tracked.txt")
	runGit(t, root, "commit", "-qm", "initial")
	return root
}

func createTestCheckpoint(t *testing.T, binary, root, content string) string {
	t.Helper()
	writeTestFile(t, root, "tracked.txt", content)
	output := runCLI(t, binary, root, "checkpoint", "create")
	id := strings.TrimSpace(output)
	if id == "" {
		t.Fatal("checkpoint create returned an empty ID")
	}
	return id
}

func createTestCheckpointWithSession(t *testing.T, binary, root, content, sessionID string) string {
	t.Helper()
	writeTestFile(t, root, "tracked.txt", content)
	output := runCLI(t, binary, root, "checkpoint", "create", "--session-id", sessionID)
	id := strings.TrimSpace(output)
	if id == "" {
		t.Fatal("checkpoint create returned an empty ID")
	}
	return id
}

func runCLI(t *testing.T, binary, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git-for-ai %v failed: %v\n%s", args, err, output)
	}
	return string(output)
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func writeTestFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
}

func assertGitFile(t *testing.T, dir, object, want string) {
	t.Helper()
	output, err := exec.Command("git", "-C", dir, "show", object).CombinedOutput()
	if err != nil {
		t.Fatalf("reading Git object %q: %v\n%s", object, err, output)
	}
	if got := string(output); got != want {
		t.Errorf("Git object %q contains %q, want %q", object, got, want)
	}
}
