package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleDER(t *testing.T) string {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "samples", "TS48_BERTLV_SUCI.der"),
		filepath.Join("samples", "TS48_BERTLV_SUCI.der"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	t.Skip("sample DER not found")
	return ""
}

func TestEnsureOutputExt(t *testing.T) {
	cases := []struct {
		path, mode, format, want string
	}{
		{"out.txt", "export", "json", "out.json"},
		{"out.json", "export", "tlv", "out.tlv"},
		{"out", "export", "annex", "out.annex.txt"},
		{"out.txt", "export", "annex", "out.annex.txt"},
		{"out.annex.txt", "export", "annex", "out.annex.txt"},
		{"profile.txt", "compile", "text", "profile.der"},
		{"a.rename2der", "export", "text", "a.txt"},
	}
	for _, tc := range cases {
		got := ensureOutputExt(tc.path, tc.mode, tc.format)
		if got != tc.want {
			t.Fatalf("ensureOutputExt(%q,%q,%q)=%q want %q", tc.path, tc.mode, tc.format, got, tc.want)
		}
	}
}

func TestProfileBaseName(t *testing.T) {
	if got := profileBaseName(`/tmp/TS48_BERTLV_SUCI.der`); got != "TS48_BERTLV_SUCI" {
		t.Fatalf("got %q", got)
	}
	// Use OS-native separators; filepath.Base is platform-specific for '\'.
	winLike := filepath.Join("x", "foo.rename2der")
	if got := profileBaseName(winLike); got != "foo" {
		t.Fatalf("got %q from %q", got, winLike)
	}
	if got := profileBaseName(`bar_decode.json`); got != "bar" {
		t.Fatalf("got %q", got)
	}
}

func TestConvertExportText(t *testing.T) {
	in := sampleDER(t)
	out := filepath.Join(t.TempDir(), "out.txt")
	res := convertProfile(in, out, "export", "text", false)
	if !res.OK {
		t.Fatalf("convert failed: %s\n%s", res.Message, res.Log)
	}
	if res.Bytes <= 0 {
		t.Fatalf("expected bytes > 0")
	}
	if !strings.Contains(res.Preview, "ProfileElement") && !strings.Contains(string(mustRead(t, out)), "ProfileElement") {
		data := mustRead(t, out)
		if !strings.Contains(string(data), "ProfileElement") && !strings.Contains(string(data), "header") {
			t.Fatalf("unexpected text export content (%d bytes)", len(data))
		}
	}
	if res.Elements <= 0 {
		t.Fatalf("expected elements > 0, got %d", res.Elements)
	}
}

func TestConvertExportTLVAndAnnex(t *testing.T) {
	in := sampleDER(t)
	dir := t.TempDir()

	tlvOut := filepath.Join(dir, "out.tlv")
	tlv := convertProfile(in, tlvOut, "export", "tlv", false)
	if !tlv.OK {
		t.Fatalf("tlv failed: %s", tlv.Message)
	}
	tlvData := string(mustRead(t, tlvOut))
	if !strings.Contains(tlvData, " ") || len(tlvData) < 32 {
		t.Fatalf("tlv dump looks empty/odd")
	}

	annexOut := filepath.Join(dir, "out.annex.txt")
	annex := convertProfile(in, annexOut, "export", "annex", false)
	if !annex.OK {
		t.Fatalf("annex failed: %s", annex.Message)
	}
	if annex.ViewMode != "annex" {
		t.Fatalf("viewMode=%q", annex.ViewMode)
	}
	if annex.ASN1Pane == "" || annex.TLVPane == "" {
		t.Fatalf("expected dual panes")
	}
}

func TestConvertRoundTripCompile(t *testing.T) {
	in := sampleDER(t)
	dir := t.TempDir()
	txt := filepath.Join(dir, "round.txt")
	der := filepath.Join(dir, "round.der")

	exp := convertProfile(in, txt, "export", "text", false)
	if !exp.OK {
		t.Fatalf("export: %s", exp.Message)
	}
	comp := convertProfile(txt, der, "compile", "text", false)
	if !comp.OK {
		t.Fatalf("compile: %s", comp.Message)
	}
	if comp.Bytes <= 0 {
		t.Fatalf("compiled empty")
	}
	again := convertProfile(der, filepath.Join(dir, "again.txt"), "export", "text", false)
	if !again.OK {
		t.Fatalf("re-export: %s", again.Message)
	}
	if again.Elements != exp.Elements {
		t.Fatalf("elements changed after round-trip: %d -> %d", exp.Elements, again.Elements)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}
