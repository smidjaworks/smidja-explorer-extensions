package main

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The files of market/ and the keys: publisher.pub holds the publisher's
// public keys, one in base64 a line, # for a comment (smidja extension keygen
// writes <key>.pub so); static.json is marketplace static's configuration, whose one
// publisher gets those keys when publish runs.

// readPublicKeys reads publisher.pub; without a key in it, the key is not
// made yet.
func readPublicKeys(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var keys []string
	lines := bufio.NewScanner(bytes.NewReader(raw))
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, err := decodeKey(line, ed25519.PublicKeySize); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		keys = append(keys, line)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%s holds no public key yet: make the publisher's key and put its .pub there (README, Publishing)", path)
	}
	return keys, nil
}

// readSigningKey reads a key file smidja extension keygen wrote: the private
// key's seed in base64.
func readSigningKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("the signing key: %w", err)
	}
	seed, err := decodeKey(strings.TrimSpace(string(raw)), ed25519.SeedSize)
	if err != nil {
		return nil, fmt.Errorf("the signing key %s: %w", path, err)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func decodeKey(text string, size int) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return nil, errors.New("not a key in base64")
	}
	if len(raw) != size {
		return nil, fmt.Errorf("a key of %d bytes, want %d", len(raw), size)
	}
	return raw, nil
}

// encodePublic is the key's public part in base64, as publisher.pub and
// mkt hold it.
func encodePublic(priv ed25519.PrivateKey) string {
	pub, _ := priv.Public().(ed25519.PublicKey)
	return base64.StdEncoding.EncodeToString(pub)
}

// writeSourceKey writes priv into dir as mkt reads a key file (JSON with
// the seed), readable by the owner only, and returns its path. The source
// is signed by the publisher's own key (decision 0007 allows one key for
// both).
func writeSourceKey(dir string, priv ed25519.PrivateKey) (string, error) {
	raw, err := json.Marshal(map[string]string{
		"public": encodePublic(priv),
		"seed":   base64.StdEncoding.EncodeToString(priv.Seed()),
	})
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "source.key")
	return path, os.WriteFile(path, raw, 0o600)
}

// The checks publish runs, as the marketplace names a publisher's checks
// (its decision 0015).
const (
	checkProduct     = "product-check" // smidja extension check: the folder as smidja explorer checks it
	checkConformance = "conformance"   // smidja extension check against the running tool
)

// releaseChecks are the checks publish ran on one release, as the static
// source's configuration lists them.
type releaseChecks struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Ran     []string `json:"ran"`
}

// writeStaticConfig copies static.json to dst with its one publisher's
// keys set to pubs and its checks to ran; everything else stays as
// written.
func writeStaticConfig(src, dst string, pubs []string, ran []releaseChecks) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	var config map[string]json.RawMessage
	if err := json.Unmarshal(raw, &config); err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	var publishers []map[string]any
	if err := json.Unmarshal(config["publishers"], &publishers); err != nil || len(publishers) != 1 {
		return fmt.Errorf("%s: publishers lists this repository's one publisher", src)
	}
	publishers[0]["keys"] = pubs
	if config["publishers"], err = json.Marshal(publishers); err != nil {
		return err
	}
	if config["checks"], err = json.Marshal(ran); err != nil {
		return err
	}
	out, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dst, out, 0o600)
}
