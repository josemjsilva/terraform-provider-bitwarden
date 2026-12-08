package provider

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestSSHPublicParts(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	sshPub, _ := ssh.NewPublicKey(pub)

	block, _ := ssh.MarshalPrivateKey(priv, "me@host")
	gotPub, gotFP, err := sshPublicParts(string(pem.EncodeToMemory(block)))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub))); gotPub != want {
		t.Errorf("public key = %q, want %q", gotPub, want)
	}
	if want := ssh.FingerprintSHA256(sshPub); gotFP != want || !strings.HasPrefix(gotFP, "SHA256:") {
		t.Errorf("fingerprint = %q, want %q", gotFP, want)
	}

	encrypted, _ := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("pw"))
	if _, _, err := sshPublicParts(string(pem.EncodeToMemory(encrypted))); err == nil || !strings.Contains(err.Error(), "passphrase") {
		t.Errorf("want passphrase error, got %v", err)
	}
	if _, _, err := sshPublicParts("-----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----\n"); err == nil || !strings.Contains(err.Error(), "OpenSSH format") {
		t.Errorf("want format error, got %v", err)
	}
	if _, _, err := sshPublicParts("-----BEGIN OPENSSH PRIVATE KEY-----\ngarbage\n-----END OPENSSH PRIVATE KEY-----\n"); err == nil {
		t.Error("want error for garbage key")
	}
}
