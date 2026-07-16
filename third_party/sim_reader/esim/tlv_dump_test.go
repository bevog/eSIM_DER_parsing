package esim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatTLVHexDump_Synthetic(t *testing.T) {
	// 80 01 02  |  a1 04  81 00  82 00
	data := []byte{
		0x80, 0x01, 0x02,
		0xa1, 0x04, 0x81, 0x00, 0x82, 0x00,
	}
	out := FormatTLVHexDump(data)
	if !strings.Contains(out, "80 01 02") {
		t.Fatalf("missing primitive line:\n%s", out)
	}
	// Short constructed must expand exhaustively (not compact one-liner)
	if !strings.Contains(out, "a1 04\n") {
		t.Fatalf("constructed tag should be on its own line:\n%s", out)
	}
	if strings.Contains(out, "a1 04 81008200") {
		t.Fatalf("must not compact short constructed TLV:\n%s", out)
	}
	if !strings.Contains(out, "    81 00") || !strings.Contains(out, "    82 00") {
		t.Fatalf("children must be indented under a1:\n%s", out)
	}
}

func TestFormatTLVHexDump_ExhaustiveA5Services(t *testing.T) {
	// a5 10 + eight empty NULL services (81..97 00) — the FAE bug case
	data := []byte{
		0xa5, 0x10,
		0x81, 0x00, 0x82, 0x00, 0x83, 0x00, 0x91, 0x00,
		0x92, 0x00, 0x95, 0x00, 0x96, 0x00, 0x97, 0x00,
	}
	out := FormatTLVHexDump(data)
	if strings.Contains(out, "a5 10 81") {
		t.Fatalf("a5 must not be compacted:\n%s", out)
	}
	want := []string{
		"a5 10\n",
		"    81 00\n",
		"    82 00\n",
		"    83 00\n",
		"    91 00\n",
		"    92 00\n",
		"    95 00\n",
		"    96 00\n",
		"    97 00\n",
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in:\n%s", strings.TrimSpace(w), out)
		}
	}
}

func TestFormatTLVHexDump_Empty(t *testing.T) {
	if FormatTLVHexDump(nil) != "" {
		t.Fatal("expected empty")
	}
}

func TestFormatTLVHexDump_TS48Header(t *testing.T) {
	// Load package DER next to testdata or repo profiles
	candidates := []string{
		filepath.Join("testdata", "TS48 V7.0 eSIM_GTP_SAIP2.3_BERTLV_SUCI.rename2der"),
		filepath.Join("..", "..", "..", "TS48 V7.0 eSIM_GTP_SAIP2.3", "TS48 V7.0 eSIM_GTP_SAIP2.3_BERTLV_SUCI.rename2der"),
		filepath.Join("..", "..", "TS48 V7.0 eSIM_GTP_SAIP2.3", "TS48 V7.0 eSIM_GTP_SAIP2.3_BERTLV_SUCI.rename2der"),
	}
	var der []byte
	var err error
	for _, p := range candidates {
		der, err = os.ReadFile(p)
		if err == nil && len(der) > 0 {
			break
		}
	}
	if len(der) == 0 {
		t.Skip("TS48 DER sample not found")
	}

	out := FormatTLVHexDump(der)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 10 {
		t.Fatalf("expected multi-line dump, got %d lines", len(lines))
	}
	// Header PE
	if !strings.HasPrefix(lines[0], "a0 819f") && !strings.HasPrefix(lines[0], "a0 81") {
		t.Fatalf("first line should be header PE a0…, got %q", lines[0])
	}
	joined := out
	// Nested primitives from reference style
	checks := []string{
		"80 01 02",
		"81 01 03",
		"82 1f 47534d41", // "GSMA…"
		"83 0a 89000123456789012341",
		"a5 10",
		"    81 00", // mandatory services expanded under a5
		"    97 00",
	}
	for _, c := range checks {
		if !strings.Contains(joined, c) {
			t.Errorf("dump missing expected fragment %q", c)
		}
	}
	if strings.Contains(joined, "a5 10 81008200") {
		t.Error("a5 mandatory-services must expand exhaustively, not compact")
	}
	// Should dump more than just the first PE (package has many top-level TLVs)
	topLevel := 0
	for _, ln := range lines {
		if len(ln) > 0 && ln[0] != ' ' {
			topLevel++
		}
	}
	if topLevel < 5 {
		t.Errorf("expected multiple top-level PEs, got %d", topLevel)
	}
}
