package doctor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// genGPGTestKey generates a throwaway GPG keypair inside a short, dedicated
// GNUPGHOME (not nested under t.TempDir(), to avoid gpg-agent's Unix socket
// path length limit) and returns the GNUPGHOME path and the key's user ID.
// The caller must remove the returned home directory.
func genGPGTestKey(t *testing.T, name string) (gnupgHome, uid string) {
	t.Helper()

	home, err := os.MkdirTemp("", "act-gpgtest-*")
	if err != nil {
		t.Fatalf("failed to create GNUPGHOME: %v", err)
	}
	if err := os.Chmod(home, 0700); err != nil {
		os.RemoveAll(home)
		t.Fatalf("failed to chmod GNUPGHOME: %v", err)
	}

	uid = name + " <" + strings.ToLower(strings.ReplaceAll(name, " ", "")) + "@example.com>"

	cmd := exec.Command("gpg", "--batch", "--homedir", home, "--passphrase", "",
		"--pinentry-mode", "loopback", "--quick-generate-key", uid, "default", "default", "never")
	if out, err := cmd.CombinedOutput(); err != nil {
		os.RemoveAll(home)
		t.Skipf("gpg key generation failed (treating as environment flakiness): %v\n%s", err, string(out))
	}

	return home, uid
}

// exportGPGPublicKey exports the armored public key for uid from the given
// GNUPGHOME.
func exportGPGPublicKey(t *testing.T, gnupgHome, uid string) string {
	t.Helper()

	cmd := exec.Command("gpg", "--batch", "--homedir", gnupgHome, "--armor", "--export", uid)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("failed to export public key: %v", err)
	}
	return string(out)
}

// signGPGArtifact creates a detached signature of artifactPath using the
// key in gnupgHome, writing the signature to sigPath.
func signGPGArtifact(t *testing.T, gnupgHome, artifactPath, sigPath string) {
	t.Helper()

	cmd := exec.Command("gpg", "--batch", "--homedir", gnupgHome, "--pinentry-mode", "loopback",
		"--passphrase", "", "--detach-sign", "--output", sigPath, artifactPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("gpg detach-sign failed (treating as environment flakiness): %v\n%s", err, string(out))
	}
}

func TestVerifyGPGSignatureFile_HappyPath(t *testing.T) {
	if !commandExists("gpg") {
		t.Skip("gpg not found on PATH; skipping GPG signature verification test")
	}

	gnupgHome, uid := genGPGTestKey(t, "Test Key")
	defer os.RemoveAll(gnupgHome)

	pubKey := exportGPGPublicKey(t, gnupgHome, uid)

	dir := t.TempDir()
	artifactPath := filepath.Join(dir, "artifact.bin")
	if err := os.WriteFile(artifactPath, []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to write artifact: %v", err)
	}

	sigPath := filepath.Join(dir, "artifact.bin.sig")
	signGPGArtifact(t, gnupgHome, artifactPath, sigPath)

	if err := verifyGPGSignatureFile(artifactPath, sigPath, pubKey); err != nil {
		t.Errorf("expected nil error for valid signature, got: %v", err)
	}
}

func TestVerifyGPGSignatureFile_TamperedArtifact(t *testing.T) {
	if !commandExists("gpg") {
		t.Skip("gpg not found on PATH; skipping GPG signature verification test")
	}

	gnupgHome, uid := genGPGTestKey(t, "Test Key Tamper")
	defer os.RemoveAll(gnupgHome)

	pubKey := exportGPGPublicKey(t, gnupgHome, uid)

	dir := t.TempDir()
	artifactPath := filepath.Join(dir, "artifact.bin")
	if err := os.WriteFile(artifactPath, []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to write artifact: %v", err)
	}

	sigPath := filepath.Join(dir, "artifact.bin.sig")
	signGPGArtifact(t, gnupgHome, artifactPath, sigPath)

	// Tamper with the artifact after signing.
	f, err := os.OpenFile(artifactPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("failed to open artifact for tampering: %v", err)
	}
	if _, err := f.WriteString("x"); err != nil {
		f.Close()
		t.Fatalf("failed to tamper artifact: %v", err)
	}
	f.Close()

	if err := verifyGPGSignatureFile(artifactPath, sigPath, pubKey); err == nil {
		t.Error("expected non-nil error for tampered artifact, got nil")
	}
}

func TestVerifyGPGSignatureFile_WrongKey(t *testing.T) {
	if !commandExists("gpg") {
		t.Skip("gpg not found on PATH; skipping GPG signature verification test")
	}

	gnupgHomeA, _ := genGPGTestKey(t, "Test Key Alice")
	defer os.RemoveAll(gnupgHomeA)

	gnupgHomeB, uidB := genGPGTestKey(t, "Test Key Bob")
	defer os.RemoveAll(gnupgHomeB)

	pubKeyB := exportGPGPublicKey(t, gnupgHomeB, uidB)

	dir := t.TempDir()
	artifactPath := filepath.Join(dir, "artifact.bin")
	if err := os.WriteFile(artifactPath, []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to write artifact: %v", err)
	}

	sigPath := filepath.Join(dir, "artifact.bin.sig")
	signGPGArtifact(t, gnupgHomeA, artifactPath, sigPath)

	// Verify signature made by key A against key B's public key.
	if err := verifyGPGSignatureFile(artifactPath, sigPath, pubKeyB); err == nil {
		t.Error("expected non-nil error when verifying against the wrong key, got nil")
	}
}

func TestVerifyGPGSignatureFile_GPGMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)

	err := verifyGPGSignatureFile("/nonexistent/artifact", "/nonexistent/sig", "not-a-real-key")
	if err == nil {
		t.Fatal("expected non-nil error when gpg is missing from PATH, got nil")
	}
	if !strings.Contains(err.Error(), "gpg not found") {
		t.Errorf("expected error message to contain %q, got: %v", "gpg not found", err)
	}
}
