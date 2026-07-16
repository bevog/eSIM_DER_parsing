package esim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatAnnexCSideBySide_HeaderOnly(t *testing.T) {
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
	// Left must be original Value Notation from generator
	if !strings.Contains(sec.ASN1, "ProfileElement") || !strings.Contains(sec.ASN1, "header") {
		t.Fatalf("ASN.1 missing header notation:\n%s", sec.ASN1)
	}
	// Must match standalone generator output for that PE
	want := GenerateValueNotationElement(&p.Elements[0], 1)
	if strings.TrimSpace(sec.ASN1) != strings.TrimSpace(want) {
		t.Fatalf("left ASN.1 must equal GenerateValueNotationElement\ngot:\n%s\nwant:\n%s", sec.ASN1, want)
	}
	// Full pane equals full profile Value Notation
	full := GenerateValueNotation(p)
	full = strings.ReplaceAll(full, "\r\n", "\n")
	full = strings.ReplaceAll(full, "\r", "\n")
	if strings.TrimSpace(doc.ASN1Pane) != strings.TrimSpace(full) {
		t.Fatalf("ASN1Pane must equal GenerateValueNotation(profile)")
	}
	if !strings.Contains(strings.ToLower(sec.TLV), "a0") {
		t.Fatalf("TLV missing a0:\n%s", sec.TLV)
	}
	text := doc.Text
	if !strings.Contains(text, "ASN.1 Format") || !strings.Contains(text, "DER TLV encoding") {
		t.Fatalf("missing column headers:\n%s", text[:annexMin(400, len(text))])
	}
	if !strings.Contains(text, " | ") {
		t.Fatal("expected column separator")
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
	if doc.Sections[0].Choice != "header" {
		t.Fatalf("first PE choice=%s", doc.Sections[0].Choice)
	}
	// Left pane is full Value Notation
	gen := GenerateValueNotation(prof)
	gen = strings.ReplaceAll(gen, "\r\n", "\n")
	gen = strings.ReplaceAll(gen, "\r", "\n")
	if strings.TrimSpace(doc.ASN1Pane) != strings.TrimSpace(gen) {
		t.Fatal("ASN1Pane diverged from GenerateValueNotation")
	}
	// Section ASN.1 matches generator per PE
	for i := range prof.Elements {
		want := GenerateValueNotationElement(&prof.Elements[i], i+1)
		got := doc.Sections[i].ASN1
		if strings.TrimSpace(got) != strings.TrimSpace(want) {
			t.Errorf("PE #%d ASN.1 diverged from generator", i+1)
		}
	}
}

func annexMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
