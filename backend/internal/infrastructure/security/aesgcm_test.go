package security

import (
	"bytes"
	"testing"
)

func TestAESGCMOpensOnlyForTheSameOwnerAndKey(t *testing.T) {
	keys, err := NewAESGCM(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := keys.Encrypt("sk-secret", "u1")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := keys.Encrypt("sk-secret", "u1")
	if bytes.Contains(sealed, []byte("sk-secret")) || bytes.Equal(sealed, again) {
		t.Errorf("sealed = %x, again = %x", sealed, again)
	}
	if plain, err := keys.Decrypt(sealed, "u1"); err != nil || plain != "sk-secret" {
		t.Errorf("decrypt = %q, %v", plain, err)
	}
	if _, err := keys.Decrypt(sealed, "u2"); err == nil {
		t.Error("another owner could decrypt")
	}
	other, _ := NewAESGCM(bytes.Repeat([]byte{2}, 32))
	if _, err := other.Decrypt(sealed, "u1"); err == nil {
		t.Error("another master key could decrypt")
	}
}
