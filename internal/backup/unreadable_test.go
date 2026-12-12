package backup

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// An unreadable file must not fail the archive: tar exits 0, the readable files are archived,
// and the skipped file is reported.
func TestTarStreamCommandSkipsUnreadableFiles(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file, so the unreadable case cannot be set up")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readable.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(dir, "secret.pem")
	if err := os.WriteFile(secret, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(secret, 0o644) })

	cmd := exec.Command("bash", "-c", BuildTarStreamCommand(dir, "", nil)+" | tar -tzf -")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("tar failed on an unreadable file: %v (stderr: %s)", err, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("./readable.txt")) {
		t.Errorf("readable file missing from archive listing: %s", stdout.String())
	}
	skipped := unreadableFiles(stderr.String())
	if len(skipped) != 1 || !bytes.Contains([]byte(skipped[0]), []byte("secret.pem")) {
		t.Errorf("unreadableFiles = %q, want one entry for secret.pem (stderr: %s)", skipped, stderr.String())
	}
}

func TestUnreadableFilesIgnoresOtherOutput(t *testing.T) {
	stderr := "tar: ./a/.erlang.cookie: Warning: Cannot open: Permission denied\n" +
		"tar: ./b: file changed as we read it\n"
	got := unreadableFiles(stderr)
	if len(got) != 1 || got[0] != "./a/.erlang.cookie: Warning: Cannot open: Permission denied" {
		t.Errorf("unreadableFiles = %q", got)
	}
}
