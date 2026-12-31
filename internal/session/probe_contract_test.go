package session

import (
	"crypto/sha256"
	"encoding/hex"
	"go/scanner"
	"go/token"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/local/lancartographer/internal/probe"
)

// Sessions compare across app versions when their probe profiles match, so
// the inventory-vN marker must change when a probe records something
// different. These values pair the marker with the code it describes.
const (
	contractMarker = "inventory-v4"
	contractHash   = "30abddfaa004d3a5"
)

var contractSources = []string{
	"../discover/liveness.go",
	"../oui/oui_data.go",
	"../probe/*.go",
	"../winutil/*arp*.go",
	"../winutil/share*.go",
}

func TestProbeMarkerMatchesProbeCode(t *testing.T) {
	methods := New(netip.MustParsePrefix("192.0.2.0/24"), probe.Options{}, "test").Profile.Methods
	marker, _, _ := strings.Cut(methods, ":")
	got := probeCodeHash(t)
	if marker == contractMarker && got == contractHash {
		return
	}
	t.Fatalf(`probe code or marker changed: marker %s (recorded %s), hash %s (recorded %s).
If the same device could now be recorded differently (port state, service,
title, certificate, name, MAC, vendor, share or discovery method), bump
inventory-vN in New in session.go. Saved baselines then stop comparing.
If observations are unchanged, keep the marker.
Either way, record the current marker and hash in this file.`, marker, contractMarker, got, contractHash)
}

// probeCodeHash covers Go tokens, so comments and formatting do not count.
func probeCodeHash(t *testing.T) string {
	t.Helper()
	var files []string
	for _, pattern := range contractSources {
		matches, err := filepath.Glob(filepath.FromSlash(pattern))
		if err != nil {
			t.Fatal(err)
		}
		matches = slices.DeleteFunc(matches, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
		if len(matches) == 0 {
			t.Fatalf("no probe source matches %s; update contractSources", pattern)
		}
		files = append(files, matches...)
	}
	slices.Sort(files)
	h := sha256.New()
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		h.Write([]byte(filepath.ToSlash(name) + "\x00"))
		var s scanner.Scanner
		fset := token.NewFileSet()
		s.Init(fset.AddFile(name, -1, len(src)), src, nil, 0)
		for {
			_, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.SEMICOLON {
				lit = "" // an inserted semicolon reads as a newline
			}
			h.Write([]byte(tok.String() + "\x00" + lit + "\x00"))
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
