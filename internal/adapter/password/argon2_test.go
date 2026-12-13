package password

import "testing"

func TestArgon2RoundTrip(t *testing.T) {
	h, err := New(Params{
		Memory:  8,
		Time:    1,
		Threads: 1,
		SaltLen: 16,
		KeyLen:  16,
		Pepper:  []byte("pepper-value-012345"),
	})
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := h.Hash("S3cure-Wiki-Pass")
	if err != nil {
		t.Fatal(err)
	}

	ok, err := h.Verify("S3cure-Wiki-Pass", encoded)
	if err != nil || !ok {
		t.Fatalf("проверка, верно=%v ошибка=%v", ok, err)
	}

	ok, err = h.Verify("wrong-password", encoded)
	if err != nil || ok {
		t.Fatalf("неверный, верно=%v ошибка=%v", ok, err)
	}

	other, err := New(Params{
		Memory:  8,
		Time:    1,
		Threads: 1,
		SaltLen: 16,
		KeyLen:  16,
		Pepper:  []byte("other-pepper-012345"),
	})
	if err != nil {
		t.Fatal(err)
	}

	ok, err = other.Verify("S3cure-Wiki-Pass", encoded)
	if err != nil || ok {
		t.Fatalf("секрет не совпал, верно=%v ошибка=%v", ok, err)
	}
}

func TestLegacyPepperedHashStillVerifies(t *testing.T) {
	const legacy = "argon2id$v=19$m=65536,t=3,p=1$+gQTonGN1hjdZSw3MKa+Rw$JlfG9sz86FHuFCF/fsbv/Viw7Unatdjz+HK9R1/GR2c"

	h, err := Recommended([]byte("legacy-pepper-0123456"))
	if err != nil {
		t.Fatal(err)
	}

	ok, err := h.Verify("S3cure-Wiki-Pass!", legacy)
	if err != nil || !ok {
		t.Fatalf("старый хеш не проходит, верно=%v ошибка=%v", ok, err)
	}

	plain, err := Recommended(nil)
	if err != nil {
		t.Fatal(err)
	}

	if ok, _ := plain.Verify("S3cure-Wiki-Pass!", legacy); ok {
		t.Fatal("хеш с pepper не должен проходить без pepper")
	}
}
