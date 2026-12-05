package util

import "testing"

func TestDecryptAcceptsPlaintextAndLegacyCiphertext(t *testing.T) {
	if got := Decrypt("secret123"); got != "secret123" {
		t.Fatalf("plaintext: got %q", got)
	}
	// 旧客户端用固定密钥打出来的密文，升级后仍要能解开。
	if got := Decrypt("ZQwiKcmlFoNOeBdvHoUOGQ=="); got != "secret123" {
		t.Fatalf("legacy ciphertext: got %q", got)
	}
	if got := Decrypt(""); got != "" {
		t.Fatalf("empty: got %q", got)
	}
}
