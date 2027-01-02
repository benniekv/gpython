// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the hash state cores, algorithm registry, SM3, RIPEMD-160,
// MD5-SHA1, BLAKE2, PBKDF2 and scrypt.

package hashlib

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// testMethod calls a Python method on obj and returns the result.
func testMethod(t *testing.T, obj pytypes.Object, name string, args ...pytypes.Object) (pytypes.Object, error) {
	t.Helper()
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		return nil, err
	}
	return pytypes.Call(attr, pytypes.Tuple(args), pytypes.NewStringDict())
}

// testErrorText returns the message of a pytypes exception error.
func testErrorText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exc, ok := err.(*pytypes.Exception); ok {
		s, _ := pytypes.StrAsString(exc)
		return s
	}
	return err.Error()
}

// sumCore returns the hex digest of a fresh algorithm over data.
func sumCore(name string, data []byte) string {
	c := LookupAlg(name).New()
	_, _ = c.Write(data)
	return hex.EncodeToString(c.Sum(nil))
}

// hashHex updates h with data and returns its hexdigest.
func hashHex(t *testing.T, h pytypes.Object, data []byte) string {
	t.Helper()
	if len(data) > 0 {
		if _, err := testMethod(t, h, "update", pytypes.Bytes(data)); err != nil {
			t.Fatalf("update failed: %v", err)
		}
	}
	out, err := testMethod(t, h, "hexdigest")
	if err != nil {
		t.Fatalf("hexdigest failed: %v", err)
	}
	return string(out.(pytypes.String))
}

// getGlobal returns the named global of a module, failing the test if absent.
func getGlobal(t *testing.T, key string) pytypes.Object {
	t.Helper()
	v, ok := hashGlobals.Get(key)
	if !ok {
		t.Fatalf("missing global %s", key)
	}
	return v
}

// TestLookupAlg checks canonical names, OpenSSL aliases, case folding and
// unknown names.
func TestLookupAlg(t *testing.T) {
	if alg := LookupAlg("md5"); alg == nil || alg.Name != "md5" || alg.DigestSize != 16 {
		t.Errorf("LookupAlg(md5) = %+v", alg)
	}
	aliases := map[string]string{
		"SHA256": "sha256", "sha3-256": "sha3_256", "SHA512-224": "sha512_224",
		"shake128": "shake_128", "shake-256": "shake_256", "blake2b512": "blake2b",
		"blake2s256": "blake2s", "md5-sha1": "md5-sha1",
	}
	for input, want := range aliases {
		alg := LookupAlg(input)
		if alg == nil || alg.Name != want {
			t.Errorf("LookupAlg(%q) = %+v, want %s", input, alg, want)
		}
	}
	for _, bad := range []string{"nope", "md5_sha1", "sha512/224", ""} {
		if alg := LookupAlg(bad); alg != nil {
			t.Errorf("LookupAlg(%q) = %+v, want nil", bad, alg)
		}
	}
	names := algNames()
	if len(names) != 19 {
		t.Errorf("algNames() has %d names, want 19: %v", len(names), names)
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Errorf("algNames() not sorted: %v", names)
		}
	}
}

// TestStdCoreClone checks that the wrapped Go hashes clone through the
// binary marshal path.
func TestStdCoreClone(t *testing.T) {
	for _, name := range []string{"md5", "sha1", "sha256", "sha512", "sha3_256"} {
		alg := LookupAlg(name)
		a := alg.New()
		_, _ = a.Write([]byte("abc"))
		b := a.Clone()
		_, _ = b.Write([]byte("def"))
		if got, want := hex.EncodeToString(b.Sum(nil)), sumCore(name, []byte("abcdef")); got != want {
			t.Errorf("%s clone digest = %s, want %s", name, got, want)
		}
		if got, want := hex.EncodeToString(a.Sum(nil)), sumCore(name, []byte("abc")); got != want {
			t.Errorf("%s original changed after clone write: %s", name, got)
		}
		a.Reset()
		if got, want := hex.EncodeToString(a.Sum(nil)), sumCore(name, nil); got != want {
			t.Errorf("%s reset digest = %s, want %s", name, got, want)
		}
	}
}

// TestMD5SHA1Core checks write, sum, clone and reset of the combined hash.
func TestMD5SHA1Core(t *testing.T) {
	c := newMD5SHA1Core()
	_, _ = c.Write([]byte("abc"))
	want := "900150983cd24fb0d6963f7d28e17f72a9993e364706816aba3e25717850c26c9cd0d89d"
	if got := hex.EncodeToString(c.Sum(nil)); got != want {
		t.Errorf("md5-sha1(abc) = %s, want %s", got, want)
	}
	clone := c.Clone()
	_, _ = clone.Write([]byte("def"))
	if hex.EncodeToString(c.Sum(nil)) != want {
		t.Error("md5-sha1 clone write changed original")
	}
	c.Reset()
	if got := hex.EncodeToString(c.Sum(nil)); got != "d41d8cd98f00b204e9800998ecf8427eda39a3ee5e6b4b0d3255bfef95601890afd80709" {
		t.Errorf("md5-sha1 reset = %s", got)
	}
}

// TestShakeCore checks write, read, clone and reset for SHAKE.
func TestShakeCore(t *testing.T) {
	s := LookupAlg("shake_128").NewXOF()
	_, _ = s.Write([]byte("abc"))
	clone := s.Clone()
	out := make([]byte, 8)
	if _, err := s.Read(out); err != nil {
		t.Fatalf("shake read failed: %v", err)
	}
	if got := hex.EncodeToString(out); got != "5881092dd818bf5c" {
		t.Errorf("shake_128(abc)[:8] = %s", got)
	}
	cloneOut := make([]byte, 8)
	if _, err := clone.Read(cloneOut); err != nil {
		t.Fatalf("clone read failed: %v", err)
	}
	if !bytes.Equal(out, cloneOut) {
		t.Errorf("shake clone output %x != %x", cloneOut, out)
	}
	s.Reset()
	_, _ = s.Write([]byte("abc"))
	out2 := make([]byte, 8)
	if _, err := s.Read(out2); err != nil {
		t.Fatalf("reset read failed: %v", err)
	}
	if !bytes.Equal(out, out2) {
		t.Errorf("shake reset output %x != %x", out2, out)
	}
}

// TestSM3Vectors checks SM3 against known vectors and state round trips.
func TestSM3Vectors(t *testing.T) {
	cases := []struct{ data, want string }{
		{"", "1ab21d8355cfa17f8e61194831e81a8f22bec8c728fefb747ed035eb5082aa2b"},
		{"abc", "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0"},
		{"abcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcdabcd",
			"debe9ff92275b8a138604889c18e5a4d6fdb70e5387e5765293dcba39c0c5732"},
	}
	for _, tc := range cases {
		h := newSM3()
		_, _ = h.Write([]byte(tc.data))
		if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
			t.Errorf("sm3(%q) = %s, want %s", tc.data, got, tc.want)
		}
	}
	h := newSM3().(*sm3Digest)
	_, _ = h.Write([]byte("abc"))
	data, err := h.MarshalBinary()
	if err != nil {
		t.Fatalf("sm3 marshal: %v", err)
	}
	h2 := newSM3().(*sm3Digest)
	if err := h2.UnmarshalBinary(data); err != nil {
		t.Fatalf("sm3 unmarshal: %v", err)
	}
	if got := hex.EncodeToString(h2.Sum(nil)); got != cases[1].want {
		t.Errorf("sm3 unmarshaled = %s", got)
	}
	if err := h2.UnmarshalBinary([]byte("short")); !errors.Is(err, errBadState) {
		t.Errorf("sm3 unmarshal bad length = %v, want errBadState", err)
	}
	if h.Size() != sm3Size || h.BlockSize() != sm3BlockSize {
		t.Errorf("sm3 sizes = %d/%d", h.Size(), h.BlockSize())
	}
}

// TestRIPEMD160Vectors checks RIPEMD-160 vectors and its marshaled state.
func TestRIPEMD160Vectors(t *testing.T) {
	cases := []struct{ data, want string }{
		{"", "9c1185a5c5e9fc54612808977ee8f548b2258d31"},
		{"abc", "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc"},
		{"message digest", "5d0689ef49d2fae572b881b123a85ffa21595f36"},
	}
	for _, tc := range cases {
		h := newRIPEMD160()
		_, _ = h.Write([]byte(tc.data))
		if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
			t.Errorf("ripemd160(%q) = %s, want %s", tc.data, got, tc.want)
		}
	}
	h := newRIPEMD160().(*ripemd160Digest)
	_, _ = h.Write([]byte("abc"))
	data, err := h.MarshalBinary()
	if err != nil {
		t.Fatalf("ripemd160 marshal: %v", err)
	}
	h2 := newRIPEMD160().(*ripemd160Digest)
	if err := h2.UnmarshalBinary(data); err != nil {
		t.Fatalf("ripemd160 unmarshal: %v", err)
	}
	if got := hex.EncodeToString(h2.Sum(nil)); got != cases[1].want {
		t.Errorf("ripemd160 unmarshaled = %s", got)
	}
	if err := h2.UnmarshalBinary([]byte("short")); !errors.Is(err, errBadState) {
		t.Errorf("ripemd160 unmarshal bad length = %v", err)
	}
}

// TestBlake2Cores checks BLAKE2b and BLAKE2s defaults, keying, tree
// parameters, incremental writes, clone and reset.
func TestBlake2Cores(t *testing.T) {
	b := newDefaultBlake2b()
	_, _ = b.Write([]byte("abc"))
	if got := hex.EncodeToString(b.Sum(nil)); got !=
		"ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923" {
		t.Errorf("blake2b(abc) = %s", got)
	}
	inc := newDefaultBlake2b()
	_, _ = inc.Write([]byte("a"))
	_, _ = inc.Write([]byte("bc"))
	if got := hex.EncodeToString(inc.Sum(nil)); got != hex.EncodeToString(b.Sum(nil)) {
		t.Errorf("blake2b incremental = %s", got)
	}
	clone := b.Clone()
	_, _ = clone.Write([]byte("d"))
	if got := hex.EncodeToString(clone.Sum(nil)); got == hex.EncodeToString(b.Sum(nil)) {
		t.Error("blake2b clone write did not change clone")
	}
	b.Reset()
	if got := hex.EncodeToString(b.Sum(nil)); got !=
		"786a02f742015903c6c6fd852552d272912f4740e15847618a86e217f71f5419d25e1031afee585313896444934eb04b903a685b1448b755d56f701afe9be2ce" {
		t.Errorf("blake2b reset = %s", got)
	}
	keyed := NewBlake2bCore(Blake2bParams{DigestSize: 48, Key: []byte("key"), Salt: []byte("salt"),
		Person: []byte("person"), Fanout: 2, Depth: 2, LeafSize: 10, NodeOffset: 5,
		NodeDepth: 1, InnerSize: 16, LastNode: true})
	_, _ = keyed.Write([]byte("abc"))
	if got := hex.EncodeToString(keyed.Sum(nil)); got !=
		"9f88b9dc9fd1386e6aebc2b681c566b632707b13c7f101b62cd0e3669189fd6215251bf45042f86a1d4c9538a922e0d0" {
		t.Errorf("blake2b keyed tree digest = %s", got)
	}

	s := newDefaultBlake2s()
	_, _ = s.Write([]byte("abc"))
	if got := hex.EncodeToString(s.Sum(nil)); got !=
		"508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982" {
		t.Errorf("blake2s(abc) = %s", got)
	}
	incS := newDefaultBlake2s()
	_, _ = incS.Write([]byte("a"))
	_, _ = incS.Write([]byte("bc"))
	if got := hex.EncodeToString(incS.Sum(nil)); got != hex.EncodeToString(s.Sum(nil)) {
		t.Errorf("blake2s incremental = %s", got)
	}
	cloneS := s.Clone()
	_, _ = cloneS.Write([]byte("d"))
	s.Reset()
	if got := hex.EncodeToString(s.Sum(nil)); got !=
		"69217a3079908094e11121d042354a7c1f55b6482ca1a51e1b250dfd1ed0eef9" {
		t.Errorf("blake2s reset = %s", got)
	}
	keyedS := NewBlake2sCore(Blake2sParams{DigestSize: 16, Key: []byte("key"), Salt: []byte("salt"),
		Person: []byte("person"), Fanout: 2, Depth: 2, LeafSize: 10, NodeOffset: 5,
		NodeDepth: 1, InnerSize: 8, LastNode: true})
	_, _ = keyedS.Write([]byte("abc"))
	if got := hex.EncodeToString(keyedS.Sum(nil)); got != "093b3cb6119666b90bdcd8999d24ad09" {
		t.Errorf("blake2s keyed tree digest = %s", got)
	}
}

// TestPBKDF2AndScrypt checks the KDF cores against known vectors and error
// paths.
func TestPBKDF2AndScrypt(t *testing.T) {
	sha256Alg := LookupAlg("sha256")
	got, err := pbkdf2HMAC(sha256Alg, []byte("password"), []byte("salt"), 1, 16)
	if err != nil {
		t.Fatalf("pbkdf2HMAC failed: %v", err)
	}
	if hex.EncodeToString(got) != "120fb6cffcf8b32c43e7225256c4f837" {
		t.Errorf("pbkdf2 = %s", hex.EncodeToString(got))
	}
	got, err = pbkdf2HMAC(LookupAlg("md5"), []byte("pw"), []byte("salt"), 2, 8)
	if err != nil || hex.EncodeToString(got) != "4be3d687bfd2830f" {
		t.Errorf("pbkdf2 md5 = %s, %v", hex.EncodeToString(got), err)
	}
	if _, err := pbkdf2HMAC(LookupAlg("shake_128"), []byte("pw"), []byte("salt"), 1, 8); err == nil {
		t.Error("pbkdf2HMAC with shake accepted")
	}

	dk, err := scryptKey([]byte("password"), []byte("NaCl"), 1024, 8, 16, 64)
	if err != nil {
		t.Fatalf("scryptKey failed: %v", err)
	}
	if hex.EncodeToString(dk) !=
		"fdbabe1c9d3472007856e7190d01e9fe7c6ad7cbc8237830e77376634b3731622eaf30d92e22a3886ff109279d9830dac727afb94a83ee6d8360cbdfa2cc0640" {
		t.Errorf("scryptKey = %s", hex.EncodeToString(dk))
	}
	short, err := scryptKey([]byte("password"), nil, 2, 1, 1, 16)
	if err != nil || hex.EncodeToString(short) != "7182d9be80a0294c8e594e789a33dc95" {
		t.Errorf("scrypt short = %s, %v", hex.EncodeToString(short), err)
	}
	for _, tc := range []struct {
		n, r, p int
	}{
		{1, 1, 1}, {3, 1, 1}, {2, 0, 1}, {2, 1, 0}, {1 << 20, 1 << 30, 1},
	} {
		if _, err := scryptKey([]byte("p"), []byte("s"), tc.n, tc.r, tc.p, 8); err == nil {
			t.Errorf("scryptKey(n=%d,r=%d,p=%d) accepted", tc.n, tc.r, tc.p)
		}
	}
}
