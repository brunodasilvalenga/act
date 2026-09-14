package doctor

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// awsCLILinuxSigningKey is the PGP public key AWS publishes for verifying
// the detached signature of the AWS CLI v2 Linux install bundles
// (awscli-exe-linux-x86_64.zip / awscli-exe-linux-aarch64.zip).
//
// Source: https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html
// Key ID: A6310ACC4672475C
// Fingerprint: FB5D B77F D5C1 18B8 0511  ADA8 A631 0ACC 4672 475C
const awsCLILinuxSigningKey = `-----BEGIN PGP PUBLIC KEY BLOCK-----

mQINBF2Cr7UBEADJZHcgusOJl7ENSyumXh85z0TRV0xJorM2B/JL0kHOyigQluUG
ZMLhENaG0bYatdrKP+3H91lvK050pXwnO/R7fB/FSTouki4ciIx5OuLlnJZIxSzx
PqGl0mkxImLNbGWoi6Lto0LYxqHN2iQtzlwTVmq9733zd3XfcXrZ3+LblHAgEt5G
TfNxEKJ8soPLyWmwDH6HWCnjZ/aIQRBTIQ05uVeEoYxSh6wOai7ss/KveoSNBbYz
gbdzoqI2Y8cgH2nbfgp3DSasaLZEdCSsIsK1u05CinE7k2qZ7KgKAUIcT/cR/grk
C6VwsnDU0OUCideXcQ8WeHutqvgZH1JgKDbznoIzeQHJD238GEu+eKhRHcz8/jeG
94zkcgJOz3KbZGYMiTh277Fvj9zzvZsbMBCedV1BTg3TqgvdX4bdkhf5cH+7NtWO
lrFj6UwAsGukBTAOxC0l/dnSmZhJ7Z1KmEWilro/gOrjtOxqRQutlIqG22TaqoPG
fYVN+en3Zwbt97kcgZDwqbuykNt64oZWc4XKCa3mprEGC3IbJTBFqglXmZ7l9ywG
EEUJYOlb2XrSuPWml39beWdKM8kzr1OjnlOm6+lpTRCBfo0wa9F8YZRhHPAkwKkX
XDeOGpWRj4ohOx0d2GWkyV5xyN14p2tQOCdOODmz80yUTgRpPVQUtOEhXQARAQAB
tCFBV1MgQ0xJIFRlYW0gPGF3cy1jbGlAYW1hem9uLmNvbT6JAlQEEwEIAD4CGwMF
CwkIBwIGFQoJCAsCBBYCAwECHgECF4AWIQT7Xbd/1cEYuAURraimMQrMRnJHXAUC
akV0ygUJDqP4lQAKCRCmMQrMRnJHXFHjD/9eyZLYcKuQOlLvtqSDtUBiEZf6ZZjM
i3ygYH8rJNtuToUH+HvSpe819urJCquXhDrlK6N+aqW0hCLtNABJG/vsafIgvIYJ
hSGgpgtNnQyMV1jViRWqPjbouw8OkYKBThUfT1i2Y+wn58ifs6ODBCmTexWtXspA
Si+Gt49xDOW0APmbOPnI+a4HJW6tVEo6MWS0WjzpiBayR3d1A4pt4YrPfSdDgpLo
h2SLQqlRqvvVZJaWBjhkErNFpfsBA06sDcPEOb0G8LBUbR4WOcdvhe5LubJbZuxC
AG9kNPCVeQP1ixwjgjXKysaxeQ6rv0VzIQgRp6tLVLWhy6AKDNvLjFSsmXZ1Wl08
Y/RlOHXlzLuQMRE6sR1wOdRxc9TsrNWTGiBK65cvSWOy03JeBkQQ8pesqltiyxI9
U21kkgiXtTSKNGfKK8pO27D81YANhRqPK7iTp6kuFiY2WtOg90KTMNlIT+Ff85Y2
b1rHj6Z0SrCkJujhWk3IBPic/wJgz01LEc/OAdUPlby90RJZcIBhSlWhT7mXnXIO
c0HWlNQrns2s3CTyYwZSiSlYe9ApeLwhjDo8NhbFuCAy61l6O5UsR4AfZxx/rGKv
2wFb1/RN/P4gNe6vmxZAPjR0AQcwD3tc2McimOLr/22kmPz8IH3I0X7WoSFr0Biz
E91G7bb0hOb/cA==
=knv7
-----END PGP PUBLIC KEY BLOCK-----`

// ssmPluginLinuxSigningKey is the PGP public key AWS publishes for
// verifying the detached signature of the Session Manager plugin Linux
// packages (session-manager-plugin.deb / session-manager-plugin.rpm).
//
// Source: https://docs.aws.amazon.com/systems-manager/latest/userguide/install-plugin-linux-verify-signature.html
// Key ID: 2C4D4AFF6F6757EE
// Fingerprint: 7959 6371 24CE 093A D501  D47A 2C4D 4AFF 6F67 57EE
const ssmPluginLinuxSigningKey = `-----BEGIN PGP PUBLIC KEY BLOCK-----

mFIEZ5ERQxMIKoZIzj0DAQcCAwQjuZy+IjFoYg57sLTGhF3aZLBaGpzB+gY6j7Ix
P7NqbpXyjVj8a+dy79gSd64OEaMxUb7vw/jug+CfRXwVGRMNtIBBV1MgU1NNIFNl
c3Npb24gTWFuYWdlciA8c2Vzc2lvbi1tYW5hZ2VyLXBsdWdpbi1zaWduZXJAYW1h
em9uLmNvbT4gKEFXUyBTeXN0ZW1zIE1hbmFnZXIgU2Vzc2lvbiBNYW5hZ2VyIFBs
dWdpbiBMaW51eCBTaWduZXIgS2V5KYkBAAQQEwgAqAUCZ5ERQ4EcQVdTIFNTTSBT
ZXNzaW9uIE1hbmFnZXIgPHNlc3Npb24tbWFuYWdlci1wbHVnaW4tc2lnbmVyQGFt
YXpvbi5jb20+IChBV1MgU3lzdGVtcyBNYW5hZ2VyIFNlc3Npb24gTWFuYWdlciBQ
bHVnaW4gTGludXggU2lnbmVyIEtleSkWIQR5WWNxJM4JOtUB1HosTUr/b2dX7gIe
AwIbAwIVCAAKCRAsTUr/b2dX7rO1AQCa1kig3lQ78W/QHGU76uHx3XAyv0tfpE9U
oQBCIwFLSgEA3PDHt3lZ+s6m9JLGJsy+Cp5ZFzpiF6RgluR/2gA861M=
=2DQm
-----END PGP PUBLIC KEY BLOCK-----`

// verifyGPGSignatureFile verifies that sigPath is a valid detached GPG
// signature of artifactPath, made by a key in publicKeyBlock. It trusts
// only publicKeyBlock — never the caller's default GPG keyring — by
// running gpg with an isolated, temporary GNUPGHOME. It fails closed:
// any error (gpg not on PATH, key import failure, bad/missing signature)
// is returned as a non-nil error and the caller must not proceed to
// install the artifact.
func verifyGPGSignatureFile(artifactPath, sigPath, publicKeyBlock string) error {
	if !commandExists("gpg") {
		return fmt.Errorf("gpg not found on PATH; install it (e.g. 'sudo apt-get install gnupg2' or 'sudo yum install gnupg2') to allow signature verification, or install manually")
	}

	gnupgHome, err := os.MkdirTemp("", "act-gpg-*")
	if err != nil {
		return fmt.Errorf("failed to create temp GNUPGHOME: %w", err)
	}
	defer os.RemoveAll(gnupgHome)
	if err := os.Chmod(gnupgHome, 0700); err != nil {
		return fmt.Errorf("failed to set GNUPGHOME permissions: %w", err)
	}

	keyFile := filepath.Join(gnupgHome, "key.asc")
	if err := os.WriteFile(keyFile, []byte(publicKeyBlock), 0600); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	importCmd := exec.Command("gpg", "--batch", "--homedir", gnupgHome, "--import", keyFile)
	if out, err := importCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gpg import failed: %w (%s)", err, string(out))
	}

	verifyCmd := exec.Command("gpg", "--batch", "--homedir", gnupgHome, "--verify", sigPath, artifactPath)
	if out, err := verifyCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gpg signature verification failed: %w\n%s", err, string(out))
	}

	return nil
}

// fetchAndVerifyGPGSignature downloads the detached signature at sigURL
// to a temp file and verifies it against artifactPath using
// verifyGPGSignatureFile. It writes progress to w.
func fetchAndVerifyGPGSignature(w io.Writer, artifactPath, sigURL, publicKeyBlock string) error {
	fmt.Fprintf(w, "Downloading signature from %s...\n", sigURL)
	sigPath, err := downloadToTempFile(sigURL, "act-sig-*.sig")
	if err != nil {
		return fmt.Errorf("failed to download signature: %w", err)
	}
	defer os.Remove(sigPath)

	if err := verifyGPGSignatureFile(artifactPath, sigPath, publicKeyBlock); err != nil {
		return err
	}
	fmt.Fprintln(w, "GPG signature verified.")
	return nil
}
