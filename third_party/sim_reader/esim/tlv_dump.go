package esim

import (
	"encoding/hex"
	"strings"

	"sim_reader/esim/asn1"
)

// FormatTLVHexDump renders BER/DER as a hierarchical TLV hex dump for FAE
// structure review (style of TS.48 SAIP reference dumps).
//
// Rules:
//   - 4-space indent per nesting level (default)
//   - Tag field: space-separated hex octets (multi-byte long tags)
//   - Length field: continuous hex (e.g. "819f", "01")
//   - Primitive / opaque value: continuous hex after length
//   - Constructed: always expand children exhaustively when value fully re-parses
//   - No size-based compacting of nested constructed TLVs (FAE needs every tag visible)
func FormatTLVHexDump(data []byte) string {
	return FormatTLVHexDumpIndent(data, 4)
}

// FormatTLVHexDumpIndent is like FormatTLVHexDump but uses indentWidth spaces
// per nesting level (Annex C examples use 2; FAE dumps often use 4).
func FormatTLVHexDumpIndent(data []byte, indentWidth int) string {
	if len(data) == 0 {
		return ""
	}
	if indentWidth < 1 {
		indentWidth = 4
	}
	var sb strings.Builder
	dumpTLVs(data, 0, indentWidth, &sb)
	out := sb.String()
	if !strings.HasSuffix(out, "\n") && out != "" {
		out += "\n"
	}
	return out
}

func dumpTLVs(data []byte, depth, indentWidth int, sb *strings.Builder) {
	indent := strings.Repeat(" ", indentWidth*depth)
	childPad := strings.Repeat(" ", indentWidth)
	off := 0
	for off < len(data) {
		a := asn1.Init(data[off:])
		if !a.Unmarshal() {
			// Malformed remainder as raw hex lines
			writeOpaqueValue(sb, indent, data[off:], 32)
			return
		}
		full := a.FullLen()
		if full <= 0 {
			// Avoid infinite loop on bad parse
			writeOpaqueValue(sb, indent, data[off:], 32)
			return
		}
		if off+full > len(data) {
			full = len(data) - off
		}
		header := data[off : off+a.HLength]
		if a.HLength > full {
			header = data[off : off+full]
		}
		value := a.Data
		tagPart, lenPart := formatTagAndLength(header)
		head := indent + tagPart + " " + lenPart

		isConstructed := a.Form == asn1.FormConstructed
		expand := isConstructed && canExpandChildren(value)

		if expand {
			// Exhaustive expansion: every nested TLV on its own indented line
			sb.WriteString(head)
			sb.WriteByte('\n')
			if len(value) > 0 {
				dumpTLVs(value, depth+1, indentWidth, sb)
			}
		} else {
			// Primitive or opaque constructed value
			if len(value) == 0 {
				sb.WriteString(head)
				sb.WriteByte('\n')
			} else if len(value) <= 48 || !isConstructed {
				// Short or primitive: single line
				sb.WriteString(head)
				sb.WriteByte(' ')
				sb.WriteString(formatValueHex(value))
				sb.WriteByte('\n')
			} else {
				// Long opaque constructed blob: tag+len line, then wrapped value
				sb.WriteString(head)
				sb.WriteByte('\n')
				writeOpaqueValue(sb, indent+childPad, value, 32)
			}
		}
		off += full
	}
}

// canExpandChildren returns true if value is a complete sequence of TLVs with no remainder.
func canExpandChildren(value []byte) bool {
	if len(value) == 0 {
		return true
	}
	off := 0
	for off < len(value) {
		a := asn1.Init(value[off:])
		if !a.Unmarshal() {
			return false
		}
		full := a.FullLen()
		if full <= 0 {
			return false
		}
		if off+full > len(value) {
			return false
		}
		// Reject "parsed" garbage that claims more than remaining without progress
		off += full
	}
	return off == len(value)
}

// formatTagAndLength splits BER header into tag field (spaced) and length field (continuous).
func formatTagAndLength(header []byte) (tagPart, lenPart string) {
	if len(header) == 0 {
		return "", ""
	}
	tagEnd := 1
	if header[0]&0x1F == 0x1F {
		// Long tag: subsequent bytes until high bit clear
		for tagEnd < len(header) {
			b := header[tagEnd]
			tagEnd++
			if b&0x80 == 0 {
				break
			}
		}
	}
	if tagEnd > len(header) {
		tagEnd = len(header)
	}
	tagBytes := header[:tagEnd]
	lenBytes := header[tagEnd:]

	// Tag: space-separated octets
	parts := make([]string, len(tagBytes))
	for i, b := range tagBytes {
		parts[i] = hex.EncodeToString([]byte{b})
	}
	tagPart = strings.Join(parts, " ")
	lenPart = formatValueHex(lenBytes)
	return tagPart, lenPart
}

func formatValueHex(v []byte) string {
	if len(v) == 0 {
		return ""
	}
	return hex.EncodeToString(v)
}

// writeOpaqueValue writes continuous hex, wrapping every maxBytes (default 32).
func writeOpaqueValue(sb *strings.Builder, indent string, v []byte, maxBytes int) {
	if maxBytes <= 0 {
		maxBytes = 32
	}
	h := formatValueHex(v)
	if h == "" {
		return
	}
	// 2 hex chars per byte
	width := maxBytes * 2
	for i := 0; i < len(h); i += width {
		end := i + width
		if end > len(h) {
			end = len(h)
		}
		sb.WriteString(indent)
		sb.WriteString(h[i:end])
		sb.WriteByte('\n')
	}
}
