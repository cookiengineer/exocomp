package protocol

import "testing"

func TestCrypto_SealOpen(t *testing.T) {

	server, err0 := NewCrypto()
	client, err1 := NewCrypto()

	if err0 != nil || err1 != nil {
		t.Fatalf("Expected key generation to succeed")
	}

	envelope, err2 := client.Seal([]byte("hello"), server.PublicKeyString())

	if err2 != nil {
		t.Fatalf("Expected seal to succeed: %v", err2)
	}

	plaintext, err3 := server.Open(envelope)

	if err3 != nil || string(plaintext) != "hello" {
		t.Fatalf("Expected hello, got %q err=%v", string(plaintext), err3)
	}

	other, _ := NewCrypto()
	_, err4 := other.Open(envelope)

	if err4 == nil {
		t.Fatalf("Expected wrong key to fail")
	}

}
