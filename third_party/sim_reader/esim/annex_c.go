package esim

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Default left column width for monospaced Annex C side-by-side export
// (TCA Profile interoperability technical specification Annex C style).
const AnnexCLeftColumnWidth = 68

// AnnexCSection is one Profile Element rendered as in Annex C:
// left = ASN.1 Value Notation, right = hierarchical DER TLV hex dump.
type AnnexCSection struct {
	Index  int    `json:"index"`
	Choice string `json:"choice"` // e.g. "header", "mf", "pukCodes"
	Title  string `json:"title"`  // human section title
	ASN1   string `json:"asn1"`
	TLV    string `json:"tlv"`
}

// AnnexCDocument is the full Annex C–style dual-column view of a profile.
type AnnexCDocument struct {
	Sections []AnnexCSection `json:"sections"`
	// Combined monospaced text (side-by-side columns, PE sections).
	Text string `json:"text"`
	// Full-document panes (all PEs concatenated) for dual-pane UIs.
	ASN1Pane string `json:"asn1Pane"`
	TLVPane  string `json:"tlvPane"`
}

// GenerateValueNotationElement renders a single ProfileElement as ASN.1 Value Notation.
func GenerateValueNotationElement(elem *ProfileElement, num int) string {
	g := &Generator{
		sb:     &strings.Builder{},
		indent: 0,
	}
	if num <= 0 {
		num = 1
	}
	g.generateProfileElement(elem, num)
	out := g.sb.String()
	// Normalize line endings to \n for UI/export consistency
	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = strings.ReplaceAll(out, "\r", "\n")
	return out
}

// BuildAnnexCDocument builds Annex C–style PE sections (ASN.1 | DER TLV).
// Uses each element's RawBytes when available (lossless), otherwise re-encodes.
// TLV indent is 2 spaces to match the specification Annex C layout.
func BuildAnnexCDocument(p *Profile) (*AnnexCDocument, error) {
	if p == nil {
		return nil, fmt.Errorf("nil profile")
	}
	doc := &AnnexCDocument{}
	var asn1All, tlvAll strings.Builder

	for i := range p.Elements {
		elem := &p.Elements[i]
		num := i + 1
		choice := getChoiceFromTag(elem.Tag)
		title := annexCSectionTitle(num, choice, elem.Tag)

		asn1Text := strings.TrimRight(GenerateValueNotationElement(elem, num), "\n") + "\n"

		der, err := encodeProfileElement(elem)
		if err != nil {
			return nil, fmt.Errorf("encode PE #%d (%s): %w", num, choice, err)
		}
		tlvText := FormatTLVHexDumpIndent(der, 2)
		if tlvText == "" {
			tlvText = "\n"
		}
		if !strings.HasSuffix(tlvText, "\n") {
			tlvText += "\n"
		}

		doc.Sections = append(doc.Sections, AnnexCSection{
			Index:  num,
			Choice: choice,
			Title:  title,
			ASN1:   asn1Text,
			TLV:    tlvText,
		})

		if i > 0 {
			asn1All.WriteByte('\n')
			tlvAll.WriteByte('\n')
		}
		asn1All.WriteString(fmt.Sprintf("-- %s\n", title))
		asn1All.WriteString(asn1Text)
		tlvAll.WriteString(fmt.Sprintf("-- %s\n", title))
		tlvAll.WriteString(tlvText)
	}

	doc.ASN1Pane = asn1All.String()
	doc.TLVPane = tlvAll.String()
	doc.Text = formatAnnexCSideBySideText(doc.Sections, AnnexCLeftColumnWidth)
	return doc, nil
}

// FormatAnnexCSideBySide returns monospaced two-column text like TCA Annex C
// (ASN.1 Format | DER TLV encoding) for the whole profile.
func FormatAnnexCSideBySide(p *Profile) (string, error) {
	doc, err := BuildAnnexCDocument(p)
	if err != nil {
		return "", err
	}
	return doc.Text, nil
}

func annexCSectionTitle(num int, choice string, tag int) string {
	if choice == "" || choice == "unknown" {
		return fmt.Sprintf("PE #%d (tag %d)", num, tag)
	}
	// Spec-style labels where known
	switch choice {
	case "header":
		return fmt.Sprintf("PE #%d - Profile HEADER", num)
	case "mf":
		return fmt.Sprintf("PE #%d - PE MF", num)
	case "pukCodes":
		return fmt.Sprintf("PE #%d - PE PUK", num)
	case "pinCodes":
		return fmt.Sprintf("PE #%d - PE PIN", num)
	case "genericFileManagement":
		return fmt.Sprintf("PE #%d - PE GenericFileManagement", num)
	case "usim":
		return fmt.Sprintf("PE #%d - PE USIM", num)
	case "opt-usim":
		return fmt.Sprintf("PE #%d - PE OPT-USIM", num)
	case "akaParameter":
		return fmt.Sprintf("PE #%d - NAA Parameters (AKA)", num)
	case "securityDomain":
		return fmt.Sprintf("PE #%d - PE SecurityDomain", num)
	case "application":
		return fmt.Sprintf("PE #%d - PE APPLICATION", num)
	case "rfm":
		return fmt.Sprintf("PE #%d - PE RFM", num)
	case "end":
		return fmt.Sprintf("PE #%d - PE End", num)
	default:
		return fmt.Sprintf("PE #%d - %s", num, choice)
	}
}

// formatAnnexCSideBySideText builds fixed-width dual columns for export/print.
func formatAnnexCSideBySideText(sections []AnnexCSection, leftWidth int) string {
	if leftWidth < 40 {
		leftWidth = AnnexCLeftColumnWidth
	}
	var sb strings.Builder
	sb.WriteString("eUICC Profile Package - Annex C style view\n")
	sb.WriteString("(ASN.1 Value Notation | DER TLV encoding)\n")
	sb.WriteString("Aligned with TCA Profile Interoperability Technical Specification Annex C.\n\n")

	for si, sec := range sections {
		if si > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(strings.Repeat("=", leftWidth+3+48))
		sb.WriteByte('\n')
		sb.WriteString(sec.Title)
		sb.WriteByte('\n')
		sb.WriteString(strings.Repeat("=", leftWidth+3+48))
		sb.WriteByte('\n')

		// Column headers
		sb.WriteString(padRight("ASN.1 Format", leftWidth))
		sb.WriteString(" | ")
		sb.WriteString("DER TLV encoding")
		sb.WriteByte('\n')
		sb.WriteString(strings.Repeat("-", leftWidth))
		sb.WriteString("-+-")
		sb.WriteString(strings.Repeat("-", 48))
		sb.WriteByte('\n')

		leftLines := splitLines(sec.ASN1)
		rightLines := splitLines(sec.TLV)
		n := len(leftLines)
		if len(rightLines) > n {
			n = len(rightLines)
		}
		for i := 0; i < n; i++ {
			left := ""
			right := ""
			if i < len(leftLines) {
				left = leftLines[i]
			}
			if i < len(rightLines) {
				right = rightLines[i]
			}
			// Soft-wrap overlong left lines so the column stays readable
			chunks := wrapDisplayWidth(left, leftWidth)
			if len(chunks) == 0 {
				chunks = []string{""}
			}
			for ci, chunk := range chunks {
				if ci == 0 {
					sb.WriteString(padRight(chunk, leftWidth))
					sb.WriteString(" | ")
					sb.WriteString(right)
					sb.WriteByte('\n')
				} else {
					// Continuation of wrapped ASN.1 line; no extra TLV on this row
					sb.WriteString(padRight(chunk, leftWidth))
					sb.WriteString(" | ")
					sb.WriteByte('\n')
				}
			}
		}
	}
	if !strings.HasSuffix(sb.String(), "\n") {
		sb.WriteByte('\n')
	}
	return sb.String()
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return []string{}
	}
	return strings.Split(s, "\n")
}

func padRight(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func displayWidth(s string) int {
	// Treat as monospaced runes (spec content is ASCII-heavy)
	return utf8.RuneCountInString(s)
}

// wrapDisplayWidth splits s into chunks of at most width display columns.
// Prefer breaking at spaces; otherwise hard-split.
func wrapDisplayWidth(s string, width int) []string {
	if width <= 0 || displayWidth(s) <= width {
		return []string{s}
	}
	var out []string
	for displayWidth(s) > width {
		// try last space within width
		runes := []rune(s)
		cut := width
		if cut > len(runes) {
			cut = len(runes)
		}
		chunk := string(runes[:cut])
		if sp := strings.LastIndex(chunk, " "); sp > width/3 {
			cut = sp
			chunk = string(runes[:cut])
			s = strings.TrimLeft(string(runes[cut:]), " ")
		} else {
			s = string(runes[cut:])
		}
		out = append(out, chunk)
	}
	if s != "" || len(out) == 0 {
		out = append(out, s)
	}
	return out
}
