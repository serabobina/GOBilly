package injection_test

import (
	"Billy/domain/injection"
	"testing"
)

func TestSealUnsealRoundTrip(t *testing.T) {
	orig := &injection.Payload{
		ControlChannelName:  "Telegram Bot API",
		ControlChannelToken: "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
		BranchPath:          "branches/testbranch1234567890abcdef",
		CloudStorageName:    "YandexDisk",
		CloudStorageToken:   "y0_AgAAAABtoken_sample_value_12345",
		EncryptionKeysJSON:  `{"SettingsKey":"k1","LogKey":"k2","KeyloggerKey":"k3","Salt":"s1"}`,
	}

	enc, key, err := injection.Seal(orig)
	if err != nil {
		t.Fatalf("Seal failed: %v", err)
	}
	if enc == "" || key == "" {
		t.Fatalf("Seal produced empty outputs")
	}

	// Ensure plaintext tokens don't leak into the base64 blobs
	if enc == orig.ControlChannelToken || key == orig.ControlChannelToken {
		t.Fatalf("token leaked verbatim")
	}

	got, err := injection.Unseal(enc, key)
	if err != nil {
		t.Fatalf("Unseal failed: %v", err)
	}

	if *got != *orig {
		t.Fatalf("roundtrip mismatch:\ngot:  %+v\nwant: %+v", *got, *orig)
	}
}

func TestUnsealEmpty(t *testing.T) {
	if _, err := injection.Unseal("", ""); err == nil {
		t.Fatalf("expected error on empty inputs")
	}
	if _, err := injection.Unseal("abc", ""); err == nil {
		t.Fatalf("expected error on empty key")
	}
}
