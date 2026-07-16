package esim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCorrelatePERows_HeaderFieldsAligned(t *testing.T) {
	// A0 ... header PE with major, minor, iccid, services
	der := []byte{
		0xa0, 0x17,
		0x80, 0x01, 0x02, // major 2
		0x81, 0x01, 0x03, // minor 3
		0x83, 0x04, 0x89, 0x01, 0x02, 0x03, // iccid
		0xa5, 0x06, // services
		0x81, 0x00, // usim
		0x84, 0x00, // milenage
		0x8b, 0x00, // javacard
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
		t.Fatal("expected section")
	}
	sec := doc.Sections[0]
	if len(sec.Rows) == 0 {
		t.Fatal("expected correlated rows")
	}

	// ASN.1 and TLV panes must have equal line counts
	aLines := splitLines(sec.ASN1)
	tLines := splitLines(sec.TLV)
	if len(aLines) != len(tLines) {
		t.Fatalf("line count mismatch ASN.1=%d TLV=%d", len(aLines), len(tLines))
	}

	// Find major-version row — must share line with 80 01 02
	foundMajor := false
	foundServices := false
	foundUsim := false
	for _, r := range sec.Rows {
		if strings.Contains(r.ASN1, "major-version") {
			foundMajor = true
			if !strings.Contains(r.TLV, "80") || !strings.Contains(r.TLV, "02") {
				t.Errorf("major-version not paired with 80 01 02:\n  ASN.1: %s\n  TLV:   %s", r.ASN1, r.TLV)
			}
		}
		if strings.Contains(r.ASN1, "eUICC-Mandatory-services") && strings.Contains(r.ASN1, "{") {
			foundServices = true
			if !strings.Contains(r.TLV, "a5") {
				t.Errorf("services open not paired with a5:\n  ASN.1: %s\n  TLV:   %s", r.ASN1, r.TLV)
			}
		}
		if strings.Contains(r.ASN1, "usim NULL") {
			foundUsim = true
			if !strings.Contains(r.TLV, "81") {
				t.Errorf("usim NULL not paired with 81:\n  ASN.1: %s\n  TLV:   %s", r.ASN1, r.TLV)
			}
		}
		// Closing braces should not steal next field's TLV
		if strings.TrimSpace(r.ASN1) == "}," || strings.TrimSpace(r.ASN1) == "}" {
			if strings.TrimSpace(r.TLV) != "" && !strings.HasPrefix(strings.TrimSpace(r.ASN1), "value") {
				// close of nested may be empty TLV — good
				if strings.Contains(r.TLV, "a6") || strings.Contains(r.TLV, "80 01") {
					t.Errorf("closing brace incorrectly paired with field TLV:\n  ASN.1: %s\n  TLV:   %s", r.ASN1, r.TLV)
				}
			}
		}
	}
	if !foundMajor {
		t.Error("missing major-version row")
	}
	if !foundServices {
		t.Error("missing services open row")
	}
	if !foundUsim {
		t.Error("missing usim NULL row")
	}

	// Global panes equal length
	if len(splitLines(doc.ASN1Pane)) != len(splitLines(doc.TLVPane)) {
		t.Fatalf("pane line mismatch %d vs %d", len(splitLines(doc.ASN1Pane)), len(splitLines(doc.TLVPane)))
	}
}

func TestCorrelatePERows_GFSTEListNotMisaligned(t *testing.T) {
	// Header with services + GFSTEList OIDs — classic misalignment case
	// a0 ...
	//   80 01 02
	//   a5 02  81 00
	//   a6 08  06 06 67810f010201
	der := []byte{
		0xa0, 0x14,
		0x80, 0x01, 0x02,
		0xa5, 0x02,
		0x81, 0x00,
		0xa6, 0x08,
		0x06, 0x06, 0x67, 0x81, 0x0f, 0x01, 0x02, 0x01,
	}
	p, err := DecodeProfile(der)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	doc, err := BuildAnnexCDocument(p)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	sec := doc.Sections[0]

	var sawCloseBeforeGFST bool
	for i, r := range sec.Rows {
		if strings.Contains(r.ASN1, "eUICC-Mandatory-GFSTEList") {
			if !strings.Contains(r.TLV, "a6") {
				t.Fatalf("GFSTEList open must pair with a6, got:\n  %s\n  %s", r.ASN1, r.TLV)
			}
			// Previous non-empty ASN.1 row should be services close, with empty TLV
			for j := i - 1; j >= 0; j-- {
				if strings.TrimSpace(sec.Rows[j].ASN1) != "" {
					if strings.Contains(sec.Rows[j].ASN1, "}") && strings.TrimSpace(sec.Rows[j].TLV) == "" {
						sawCloseBeforeGFST = true
					}
					break
				}
			}
		}
		if strings.Contains(r.ASN1, "{ 2 23 143") || strings.Contains(r.ASN1, "{ 2 23 143 1 2 1 }") {
			if !strings.Contains(r.TLV, "06") {
				t.Errorf("OID text not paired with 06 TLV:\n  %s\n  %s", r.ASN1, r.TLV)
			}
		}
	}
	if !sawCloseBeforeGFST {
		// print rows for debug
		for _, r := range sec.Rows {
			t.Logf("%-50s | %s", r.ASN1, r.TLV)
		}
		t.Error("expected services closing brace with empty TLV before GFSTEList")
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
	// Every section must have equal ASN.1 / TLV lines
	for _, sec := range doc.Sections {
		al := len(splitLines(sec.ASN1))
		tl := len(splitLines(sec.TLV))
		if al != tl {
			t.Errorf("%s: ASN.1 lines=%d TLV lines=%d", sec.Title, al, tl)
		}
	}
	if len(splitLines(doc.ASN1Pane)) != len(splitLines(doc.TLVPane)) {
		t.Fatalf("pane lines ASN.1=%d TLV=%d", len(splitLines(doc.ASN1Pane)), len(splitLines(doc.TLVPane)))
	}
	// Header PE: major-version aligned
	h := doc.Sections[0]
	for _, r := range h.Rows {
		if strings.Contains(r.ASN1, "major-version") && !strings.Contains(r.TLV, "80") {
			t.Errorf("header major-version misaligned: %q | %q", r.ASN1, r.TLV)
		}
		if strings.Contains(r.ASN1, "iccid") && !strings.Contains(r.TLV, "83") {
			t.Errorf("header iccid misaligned: %q | %q", r.ASN1, r.TLV)
		}
	}
}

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
	text := doc.Text
	if !strings.Contains(text, "ASN.1 Format") || !strings.Contains(text, "DER TLV encoding") {
		t.Fatalf("missing column headers")
	}
	if !strings.Contains(text, " | ") {
		t.Fatal("expected column separator")
	}
	if !strings.Contains(text, "line-correlated") {
		t.Fatal("expected correlation note in header")
	}
}
