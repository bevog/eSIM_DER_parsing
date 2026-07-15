package esim

import (
	"encoding/hex"
	"strings"

	"sim_reader/esim/asn1"
)

func tagLen(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	if b[0]&0x1F != 0x1F {
		return 1
	}
	for i := 1; i < len(b); i++ {
		if b[i]&0x80 == 0 {
			return i + 1
		}
	}
	return len(b)
}

// FormatHexdump generates a structured hexdump of an ASN.1 DER packet.
func FormatHexdump(data []byte) string {
	var sb strings.Builder
	doFormatHexdump(data, 0, &sb)
	return sb.String()
}

func doFormatHexdump(data []byte, indent int, sb *strings.Builder) {
	a := asn1.Init(data)

	// We'll track sequence of simple primitives
	var OIDs []string

	for a.PacketLen() > 0 {
		origPacket := a.Packet
		if !a.Unmarshal() {
			sb.WriteString(strings.Repeat("    ", indent))
			dataHex := hex.EncodeToString(origPacket)
			for i := 0; i < len(dataHex); i += 64 {
				end := i + 64
				if end > len(dataHex) {
					end = len(dataHex)
				}
				if i > 0 {
					sb.WriteString(strings.Repeat("    ", indent))
				}
				sb.WriteString(dataHex[i:end])
				sb.WriteString(" \n")
			}
			break
		}

		header := origPacket[:a.HLength]
		tLen := tagLen(header)
		tagHex := hex.EncodeToString(header[:tLen])
		lenHex := hex.EncodeToString(header[tLen:])

		if tagHex == "06" && a.Form == asn1.FormPrimitive {
			// This is an OID. Buffer it to print 2 per line.
			dataHex := hex.EncodeToString(a.Data)
			OIDs = append(OIDs, tagHex+lenHex+dataHex)
			continue
		} else {
			// Flush OIDs
			flushOIDs(OIDs, indent, sb)
			OIDs = nil
		}

		sb.WriteString(strings.Repeat("    ", indent))
		sb.WriteString(tagHex)
		if lenHex != "" {
			sb.WriteString(" ")
			sb.WriteString(lenHex)
		}

		if a.Form == asn1.FormConstructed {
			sb.WriteString("  \n")
			doFormatHexdump(a.Data, indent+1, sb)
			if len(a.Padding) > 0 {
				sb.WriteString(strings.Repeat("    ", indent))
				sb.WriteString(hex.EncodeToString(a.Padding))
				sb.WriteString(" \n")
			}
		} else {
			if len(a.Data) > 0 {
				sb.WriteString(" ")
				dataHex := hex.EncodeToString(a.Data)
				if len(dataHex) <= 64 {
					sb.WriteString(dataHex)
					sb.WriteString(" \n")
				} else {
					sb.WriteString("  \n")
					for i := 0; i < len(dataHex); i += 64 {
						end := i + 64
						if end > len(dataHex) {
							end = len(dataHex)
						}
						sb.WriteString(strings.Repeat("    ", indent+1))
						sb.WriteString(dataHex[i:end])
						sb.WriteString(" \n")
					}
				}
			} else {
				sb.WriteString(" \n")
			}
		}
	}

	flushOIDs(OIDs, indent, sb)
}

func flushOIDs(OIDs []string, indent int, sb *strings.Builder) {
	if len(OIDs) == 0 {
		return
	}

	for i := 0; i < len(OIDs); i += 2 {
		sb.WriteString(strings.Repeat("    ", indent))
		sb.WriteString(OIDs[i])
		if i+1 < len(OIDs) {
			sb.WriteString(OIDs[i+1])
		}
		sb.WriteString(" \n")
	}
}
