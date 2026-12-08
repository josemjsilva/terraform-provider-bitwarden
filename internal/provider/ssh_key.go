package provider

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// sshPublicParts parses an OpenSSH private key and returns the public key in
// authorized_keys format (without comment) and its SHA256 fingerprint, the
// same values the Bitwarden apps store. The CLI doesn't derive them itself.
func sshPublicParts(privateKey string) (publicKey, fingerprint string, err error) {
	if !strings.Contains(privateKey, "-----BEGIN OPENSSH PRIVATE KEY-----") {
		return "", "", errors.New("the private key must be in OpenSSH format (`ssh-keygen` default, or tls_private_key's private_key_openssh)")
	}
	signer, err := ssh.ParsePrivateKey([]byte(privateKey))
	if err != nil {
		var missing *ssh.PassphraseMissingError
		if errors.As(err, &missing) {
			return "", "", errors.New("passphrase-protected keys are not supported: Bitwarden stores the key unencrypted")
		}
		return "", "", fmt.Errorf("invalid private key: %w", err)
	}
	pub := signer.PublicKey()
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))), ssh.FingerprintSHA256(pub), nil
}
