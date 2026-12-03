package pqcrypto

import "testing"

func TestMLDSA65(t *testing.T) {
	pub, priv, err := Generate()
	if err != nil {
		t.Fatal(err)
	}

	msg := []byte("QuantumOak consensus")

	sig, err := Sign(priv, msg)
	if err != nil {
		t.Fatal(err)
	}

	if !Verify(pub, msg, sig) {
		t.Fatal("valid signature rejected")
	}

	if len(pub) != 1952 {
		t.Fatal("incorrect public key size")
	}

	if len(sig) != 3309 {
		t.Fatal("incorrect signature size")
	}

	t.Run("tampered message", func(t *testing.T) {
		if Verify(pub, []byte("forged"), sig) {
			t.Fatal("forged message accepted")
		}
	})

	t.Run("tampered signature", func(t *testing.T) {
		forged := append([]byte(nil), sig...)
		forged[0] ^= 1

		if Verify(pub, msg, forged) {
			t.Fatal("forged signature accepted")
		}
	})

	t.Run("wrong signer", func(t *testing.T) {
		other, _, err := Generate()
		if err != nil {
			t.Fatal(err)
		}

		if Verify(other, msg, sig) {
			t.Fatal("wrong signer accepted")
		}
	})

	t.Run("truncated signature", func(t *testing.T) {
		if Verify(pub, msg, sig[:100]) {
			t.Fatal("truncated signature accepted")
		}
	})

	t.Run("invalid public key", func(t *testing.T) {
		if Verify(nil, msg, sig) {
			t.Fatal("invalid public key accepted")
		}
	})

	t.Run("invalid private key", func(t *testing.T) {
		if _, err := Sign(nil, msg); err == nil {
			t.Fatal("invalid private key accepted")
		}
	})
}

func BenchmarkSign(b *testing.B) {
	_, priv, err := Generate()
	if err != nil {
		b.Fatal(err)
	}

	msg := []byte("QuantumOak transaction")

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := Sign(priv, msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify(b *testing.B) {
	pub, priv, err := Generate()
	if err != nil {
		b.Fatal(err)
	}

	msg := []byte("QuantumOak transaction")

	sig, err := Sign(priv, msg)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if !Verify(pub, msg, sig) {
			b.Fatal("verification failed")
		}
	}
}
