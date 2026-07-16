package esim

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"

	"sim_reader/esim/asn1"
)

// annexRow is one correlated pair: ASN.1 text on the left, DER TLV hex on the right.
// Both sides share the same row index so lines can be compared 1:1.
type annexRow struct {
	ASN1 string
	TLV  string
}

type tlvNode struct {
	header []byte
	value  []byte
	class  int
	form   asn1.Form
	tagNum int
}

// correlatePERows walks the PE DER TLV tree and emits one dual-column row per
// structural item (field open, primitive value, or constructed close), so ASN.1
// lines and TLV lines stay aligned for comparison (TCA Annex C style).
func correlatePERows(elem *ProfileElement, num int, der []byte) []annexRow {
	if num <= 0 {
		num = 1
	}
	choice := getChoiceFromTag(elem.Tag)
	if len(der) == 0 {
		return []annexRow{{
			ASN1: fmt.Sprintf("value%d ProfileElement ::= %s : { }", num, choice),
			TLV:  "",
		}}
	}

	a := asn1.Init(der)
	if !a.Unmarshal() {
		return fallbackUncorrelated(elem, num, der)
	}
	full := a.FullLen()
	if full <= 0 || full > len(der) {
		return fallbackUncorrelated(elem, num, der)
	}

	var rows []annexRow

	// Outer PE tag line ↔ valueN ProfileElement ::= choice : {
	tagPart, lenPart := formatTagAndLength(der[:a.HLength])
	rows = append(rows, annexRow{
		ASN1: fmt.Sprintf("value%d ProfileElement ::= %s : {", num, choice),
		TLV:  tagPart + " " + lenPart,
	})

	// Content of PE (correlated)
	schema := peContentSchema(choice)
	rows = append(rows, walkCorrelated(a.Data, 1, 1, schema)...)

	// Closing brace of PE (no TLV on this row)
	rows = append(rows, annexRow{ASN1: "}", TLV: ""})

	// Trailing bytes after outer PE (rare)
	if full < len(der) {
		rows = append(rows, walkCorrelated(der[full:], 0, 0, nil)...)
	}
	return rows
}

// fallbackUncorrelated keeps previous behaviour if DER cannot be parsed as TLV.
func fallbackUncorrelated(elem *ProfileElement, num int, der []byte) []annexRow {
	asn1Text := strings.TrimRight(GenerateValueNotationElement(elem, num), "\n")
	tlvText := strings.TrimRight(FormatTLVHexDumpIndent(der, 2), "\n")
	left := splitLines(asn1Text)
	right := splitLines(tlvText)
	n := len(left)
	if len(right) > n {
		n = len(right)
	}
	rows := make([]annexRow, 0, n)
	for i := 0; i < n; i++ {
		r := annexRow{}
		if i < len(left) {
			r.ASN1 = left[i]
		}
		if i < len(right) {
			r.TLV = right[i]
		}
		rows = append(rows, r)
	}
	return rows
}

// walkCorrelated parses a SEQUENCE of TLVs and emits dual rows (1:1 ASN.1 ↔ TLV).
func walkCorrelated(data []byte, asn1Depth, tlvDepth int, schema *annexSchema) []annexRow {
	if len(data) == 0 {
		return nil
	}

	nodes, rest := parseTLVNodes(data)
	var rows []annexRow
	indent := strings.Repeat("  ", asn1Depth)
	tlvPad := strings.Repeat(" ", 2*tlvDepth)

	for i, n := range nodes {
		isLast := i == len(nodes)-1
		comma := ","
		if isLast {
			comma = ""
		}

		tagPart, lenPart := formatTagAndLength(n.header)
		tlvHead := tlvPad + tagPart + " " + lenPart

		f := (*annexField)(nil)
		if schema != nil {
			f = schema.lookup(n.class, n.tagNum)
		}

		name := ""
		style := styleAuto
		var childSchema *annexSchema
		if f != nil {
			name = f.Name
			style = f.Style
			childSchema = f.Child
		}

		isConstructed := n.form == asn1.FormConstructed
		expand := isConstructed && canExpandChildren(n.value)

		if expand {
			openName := name
			if openName == "" {
				openName = defaultFieldName(n.class, n.tagNum, true)
			}
			var leftOpen string
			if openName == "" {
				leftOpen = indent + "{"
			} else {
				leftOpen = indent + openName + " {"
			}
			rows = append(rows, annexRow{ASN1: leftOpen, TLV: tlvHead})

			cs := childSchema
			if cs == nil {
				// Generic child schema: know OIDs and SEQUENCEs
				cs = &annexSchema{
					Univ: map[int]*annexField{
						6:  {Name: "", Style: styleOID},
						16: {Name: "", Style: styleOpen},
					},
				}
			}
			rows = append(rows, walkCorrelated(n.value, asn1Depth+1, tlvDepth+1, cs)...)
			rows = append(rows, annexRow{ASN1: indent + "}" + comma, TLV: ""})
			continue
		}

		// Primitive / opaque
		left := indent + formatPrimitiveASN1From(name, n.class, n.tagNum, n.value, style, isConstructed) + comma
		if len(n.value) == 0 {
			rows = append(rows, annexRow{ASN1: left, TLV: tlvHead})
			continue
		}
		valHex := formatValueHex(n.value)
		if len(n.value) <= 48 || !isConstructed {
			rows = append(rows, annexRow{ASN1: left, TLV: tlvHead + " " + valHex})
			continue
		}
		// Long opaque constructed blob: ASN.1 on first row with tag+len; hex continues
		rows = append(rows, annexRow{ASN1: left, TLV: tlvHead})
		for _, cont := range wrapHexLines(n.value, 32, tlvPad+"  ") {
			rows = append(rows, annexRow{ASN1: "", TLV: cont})
		}
	}

	if len(rest) > 0 {
		for _, cont := range wrapHexLines(rest, 32, tlvPad) {
			rows = append(rows, annexRow{ASN1: indent + "-- raw", TLV: cont})
		}
	}
	return rows
}

func parseTLVNodes(data []byte) (nodes []tlvNode, rest []byte) {
	off := 0
	for off < len(data) {
		a := asn1.Init(data[off:])
		if !a.Unmarshal() {
			return nodes, data[off:]
		}
		full := a.FullLen()
		if full <= 0 {
			return nodes, data[off:]
		}
		if off+full > len(data) {
			full = len(data) - off
		}
		hEnd := a.HLength
		if hEnd > full {
			hEnd = full
		}
		nodes = append(nodes, tlvNode{
			header: data[off : off+hEnd],
			value:  a.Data,
			class:  int(a.Class),
			form:   a.Form,
			tagNum: a.FullTag,
		})
		off += full
	}
	return nodes, nil
}

func formatPrimitiveASN1From(name string, class, tagNum int, value []byte, style annexStyle, constructed bool) string {
	if name == "" {
		name = defaultFieldName(class, tagNum, constructed)
	}
	switch style {
	case styleNull:
		return name + " NULL"
	case styleInt:
		return fmt.Sprintf("%s %d", name, decodeInteger(value))
	case styleUTF8:
		return fmt.Sprintf("%s \"%s\"", name, escapeASN1String(string(value)))
	case styleHex, styleRaw:
		return fmt.Sprintf("%s '%s'H", name, strings.ToUpper(hex.EncodeToString(value)))
	case styleOID:
		oidTxt := formatOIDBraces(decodeOID(value))
		if name == "" {
			return oidTxt
		}
		return name + " " + oidTxt
	default:
		if len(value) == 0 {
			return name + " NULL"
		}
		if class == 0 && tagNum == 6 {
			return formatOIDBraces(decodeOID(value))
		}
		// Prefer integer for known numeric field names
		if len(value) <= 4 && nameLooksNumeric(name) {
			return fmt.Sprintf("%s %d", name, decodeInteger(value))
		}
		if isPrintableUTF8(value) && len(value) >= 2 {
			return fmt.Sprintf("%s \"%s\"", name, escapeASN1String(string(value)))
		}
		if name == "" {
			return fmt.Sprintf("'%s'H", strings.ToUpper(hex.EncodeToString(value)))
		}
		return fmt.Sprintf("%s '%s'H", name, strings.ToUpper(hex.EncodeToString(value)))
	}
}

func nameLooksNumeric(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "version") ||
		strings.Contains(n, "identification") ||
		strings.Contains(n, "offset") ||
		strings.Contains(n, "keyreference") ||
		n == "keyreference" ||
		strings.Contains(n, "retry") ||
		strings.Contains(n, "attempts") ||
		strings.Contains(n, "attributes")
}

func defaultFieldName(class, tagNum int, constructed bool) string {
	switch class {
	case 0: // universal
		switch tagNum {
		case 6:
			return "" // OID shown as braces only
		case 16:
			return "" // SEQUENCE → bare { }
		case 4:
			return "octetString"
		case 2:
			return "integer"
		case 5:
			return "null"
		default:
			if constructed {
				return fmt.Sprintf("univ-%d", tagNum)
			}
			return fmt.Sprintf("univ-%d", tagNum)
		}
	case 1: // application
		return fmt.Sprintf("app-%d", tagNum)
	case 2: // context-specific
		return fmt.Sprintf("[%d]", tagNum)
	default:
		return fmt.Sprintf("tag-%d", tagNum)
	}
}

func formatOIDBraces(oid OID) string {
	if len(oid) == 0 {
		return "{ }"
	}
	parts := make([]string, len(oid))
	for i, v := range oid {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return "{ " + strings.Join(parts, " ") + " }"
}

func escapeASN1String(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

func isPrintableUTF8(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	s := string(b)
	for _, r := range s {
		if r == 0xFFFD {
			return false
		}
		if r < 32 && r != '\t' {
			return false
		}
		if !unicode.IsPrint(r) && r != '\t' {
			return false
		}
	}
	return true
}

func wrapHexLines(v []byte, maxBytes int, indent string) []string {
	if maxBytes <= 0 {
		maxBytes = 32
	}
	h := formatValueHex(v)
	if h == "" {
		return nil
	}
	width := maxBytes * 2
	var out []string
	for i := 0; i < len(h); i += width {
		end := i + width
		if end > len(h) {
			end = len(h)
		}
		out = append(out, indent+h[i:end])
	}
	return out
}

// rowsToColumns splits correlated rows into equal-length column texts.
func rowsToColumns(rows []annexRow) (asn1Col, tlvCol string) {
	var a, t strings.Builder
	for _, r := range rows {
		a.WriteString(r.ASN1)
		a.WriteByte('\n')
		t.WriteString(r.TLV)
		t.WriteByte('\n')
	}
	return a.String(), t.String()
}
