package esim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatAnnexCSideBySide_HeaderOnly(t *testing.T) {
	// Minimal synthetic header PE via raw DER decode path
	// A0 0B
	//   80 01 02  major
	//   81 01 03  minor
	//   83 04 89 01 02 03  iccid (4 bytes for test)
	der := []byte{
		0xa0, 0x0b,
		0x80, 0x01, 0x02,
		0x81, 0x01, 0x03,
		0x83, 0x04, 0x89, 0x01, 0x02, 0x03,
	}
	p, err := DecodeProfile(der)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	doc, err := BuildAnnexCDocument(p)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(doc.Sections) < 1 {
		t.Fatal("expected at least one section")
	}
	sec := doc.Sections[0]
	if sec.Choice != "header" {
		t.Fatalf("choice=%q", sec.Choice)
	}
	if !strings.Contains(sec.ASN1, "ProfileElement") || !strings.Contains(sec.ASN1, "header") {
		t.Fatalf("ASN.1 missing header notation:\n%s", sec.ASN1)
	}
	if !strings.Contains(sec.TLV, "a0") && !strings.Contains(sec.TLV, "A0") {
		// our dump uses lowercase hex
		if !strings.Contains(strings.ToLower(sec.TLV), "a0") {
			t.Fatalf("TLV missing a0:\n%s", sec.TLV)
		}
	}
	text := doc.Text
	if !strings.Contains(text, "ASN.1 Format") || !strings.Contains(text, "DER TLV encoding") {
		t.Fatalf("missing column headers:\n%s", text[:annexMin(400, len(text))])
	}
	if !strings.Contains(text, " | ") {
		t.Fatal("expected column separator")
	}
	if doc.ASN1Pane == "" || doc.TLVPane == "" {
		t.Fatal("panes should be non-empty")
	}
}

func TestFormatAnnexCSideBySide_TS48(t *testing.T) {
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
		t.Skip("TS48 sample DER not found")
	}
	prof, err := DecodeProfile(der)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	doc, err := BuildAnnexCDocument(prof)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(doc.Sections) != len(prof.Elements) {
		t.Fatalf("sections=%d elements=%d", len(doc.Sections), len(prof.Elements))
	}
	if len(doc.Text) < 200 {
		t.Fatalf("text too short: %d", len(doc.Text))
	}
	// First section should be header
	if doc.Sections[0].Choice != "header" {
		t.Fatalf("first PE choice=%s", doc.Sections[0].Choice)
	}
	// TLV pane uses 2-space indent (Annex C)
	if !strings.Contains(doc.Sections[0].TLV, "\n  ") {
		// at least one nested line with 2-space indent expected for constructed PE
		t.Logf("TLV sample:\n%s", doc.Sections[0].TLV[:annexMin(300, len(doc.Sections[0].TLV))])
	}
}

func annexMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
