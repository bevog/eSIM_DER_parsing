package main

import (
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"sim_reader/esim"
)

// ConvertResult is returned to the UI / CLI.
type ConvertResult struct {
	OK       bool   `json:"ok"`
	Message  string `json:"message"`
	Output   string `json:"output,omitempty"`
	Bytes    int    `json:"bytes,omitempty"`
	Log      string `json:"log,omitempty"`
	Preview  string `json:"preview,omitempty"`
	ICCID    string `json:"iccid,omitempty"`
	Elements int    `json:"elements,omitempty"`
	InFormat string `json:"inputFormat,omitempty"`
	// Annex C dual-pane content (format=annex only)
	ViewMode string `json:"viewMode,omitempty"` // "annex" when side-by-side panes available
	ASN1Pane string `json:"asn1Pane,omitempty"`
	TLVPane  string `json:"tlvPane,omitempty"`
}

// loadProfileAuto loads a profile from DER, PEM, rename2der, or ASN.1 Value Notation text.
// Returns the profile and a short detected-format label for logging.
func loadProfileAuto(path string) (*esim.Profile, string, error) {
	lower := strings.ToLower(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	return loadProfileBytes(data, lower)
}

// loadRawBinary returns DER profile-package bytes for TLV dump.
// PEM is unwrapped; ASN.1 Value Notation text is compiled to DER first.
func loadRawBinary(path string) ([]byte, string, error) {
	lower := strings.ToLower(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	trim := strings.TrimSpace(string(data))

	// Value Notation → encode
	if strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".asn1") || strings.HasSuffix(lower, ".asn") ||
		(strings.Contains(trim, "ProfileElement") && strings.Contains(trim, "::=")) {
		// If file is already a TLV dump (hex), do not treat as Value Notation
		if !looksLikeTLVDump(trim) {
			p, err := esim.ParseValueNotation(string(data))
			if err != nil {
				return nil, "asn1-text", err
			}
			der, err := esim.EncodeProfile(p)
			return der, "asn1-text", err
		}
	}

	forcePEM := strings.HasSuffix(lower, ".pem")
	if forcePEM || looksLikePEM(data) {
		der, label, err := decodePEMToDER(data)
		if err != nil {
			if forcePEM {
				return nil, "pem", err
			}
		} else {
			return der, label, nil
		}
	}

	if strings.HasSuffix(lower, ".der") || strings.HasSuffix(lower, ".rename2der") ||
		strings.HasSuffix(lower, ".bin") || strings.HasSuffix(lower, ".cer") || looksLikeDER(data) {
		return data, "der", nil
	}

	// Fallbacks
	if der, label, err := decodePEMToDER(data); err == nil {
		return der, label, nil
	}
	if looksLikeDER(data) {
		return data, "der", nil
	}
	// Last: try parse Value Notation and encode
	if p, err := esim.ParseValueNotation(string(data)); err == nil {
		der, err2 := esim.EncodeProfile(p)
		return der, "asn1-text", err2
	}
	return nil, "unknown", fmt.Errorf("unrecognized binary input for TLV dump")
}

func looksLikeTLVDump(s string) bool {
	// Heuristic: first non-empty line looks like "a0 819f" / "80 01 02"
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 1 {
			return false
		}
		// hex token(s)
		for _, p := range parts {
			if len(p) < 2 || len(p)%2 != 0 {
				// length field may be multi-byte continuous hex ok; tags are 2 hex chars each
				for _, c := range p {
					if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
						return false
					}
				}
				continue
			}
			for _, c := range p {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
					return false
				}
			}
		}
		return true
	}
	return false
}

func loadProfileBytes(data []byte, nameHint string) (*esim.Profile, string, error) {
	lower := strings.ToLower(nameHint)
	trim := strings.TrimSpace(string(data))

	// Explicit ASN.1 Value Notation text
	if strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".asn1") || strings.HasSuffix(lower, ".asn") {
		p, err := esim.ParseValueNotation(string(data))
		return p, "asn1-text", err
	}
	if strings.Contains(trim, "ProfileElement") && strings.Contains(trim, "::=") {
		p, err := esim.ParseValueNotation(string(data))
		return p, "asn1-text", err
	}

	// PEM by extension or content (-----BEGIN … ----- / base64 body)
	forcePEM := strings.HasSuffix(lower, ".pem")
	if forcePEM || looksLikePEM(data) {
		der, label, err := decodePEMToDER(data)
		if err != nil {
			if forcePEM {
				return nil, "pem", err
			}
			// content looked PEM-like but failed — try raw DER below
		} else {
			p, err := esim.DecodeProfile(der)
			return p, label, err
		}
	}

	// Raw DER / .der / .rename2der / .bin / binary .cer
	if strings.HasSuffix(lower, ".der") || strings.HasSuffix(lower, ".rename2der") ||
		strings.HasSuffix(lower, ".bin") || strings.HasSuffix(lower, ".cer") ||
		looksLikeDER(data) {
		p, err := esim.DecodeProfile(data)
		return p, "der", err
	}

	// Last resort: try DER, then PEM, then value notation
	if p, err := esim.DecodeProfile(data); err == nil {
		return p, "der", nil
	}
	if der, label, err := decodePEMToDER(data); err == nil {
		p, err2 := esim.DecodeProfile(der)
		return p, label, err2
	}
	if p, err := esim.ParseValueNotation(string(data)); err == nil {
		return p, "asn1-text", nil
	}
	return nil, "unknown", fmt.Errorf("unrecognized input (expected DER, PEM, or ASN.1 Value Notation text)")
}

func looksLikePEM(data []byte) bool {
	s := string(data)
	if strings.Contains(s, "-----BEGIN") && strings.Contains(s, "-----END") {
		return true
	}
	// Loose PEM: mostly base64 lines, no binary
	trim := strings.TrimSpace(s)
	if len(trim) < 32 {
		return false
	}
	for _, r := range trim {
		if r > 127 || (!unicode.IsLetter(r) && !unicode.IsDigit(r) &&
			r != '+' && r != '/' && r != '=' && r != '\n' && r != '\r' && r != ' ' && r != '\t') {
			return false
		}
	}
	// Try decode as pure base64 body
	compact := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, trim)
	if len(compact) < 32 || len(compact)%4 != 0 {
		return false
	}
	_, err := base64.StdEncoding.DecodeString(compact)
	return err == nil
}

func looksLikeDER(data []byte) bool {
	if len(data) < 2 {
		return false
	}
	// ASN.1 SEQUENCE / context-specific constructed tags common in PE packages
	b0 := data[0]
	return b0 == 0x30 || b0 == 0x31 || (b0&0x20) != 0 || b0 == 0xA0 || b0 == 0xBF
}

// decodePEMToDER extracts binary DER from PEM or PEM-like base64.
func decodePEMToDER(data []byte) ([]byte, string, error) {
	// Standard PEM block(s) — use first non-empty
	rest := data
	var blocks [][]byte
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if len(block.Bytes) > 0 {
			blocks = append(blocks, block.Bytes)
		}
	}
	if len(blocks) == 1 {
		return blocks[0], "pem", nil
	}
	if len(blocks) > 1 {
		// Concatenate (some tools wrap multi-TLV as multiple PEM blocks)
		var all []byte
		for _, b := range blocks {
			all = append(all, b...)
		}
		return all, "pem-multi", nil
	}

	// No PEM headers: treat as base64 of DER
	trim := strings.TrimSpace(string(data))
	compact := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, trim)
	if compact == "" {
		return nil, "pem", fmt.Errorf("empty PEM/base64 content")
	}
	raw, err := base64.StdEncoding.DecodeString(compact)
	if err != nil {
		// try raw URL encoding / no padding
		raw, err = base64.RawStdEncoding.DecodeString(compact)
	}
	if err != nil {
		return nil, "pem", fmt.Errorf("PEM/base64 decode: %w", err)
	}
	if len(raw) == 0 {
		return nil, "pem", fmt.Errorf("PEM/base64 decoded to empty data")
	}
	return raw, "pem-base64", nil
}

// outputExt returns the file extension (including leading dot) for mode/format.
func outputExt(mode, format string) string {
	if mode == "compile" {
		return ".der"
	}
	switch strings.ToLower(format) {
	case "json":
		return ".json"
	case "tlv":
		return ".tlv"
	case "annex", "annexc", "sidebyside", "side-by-side":
		// Monospaced dual-column export (ASN.1 | DER TLV), like TCA Annex C
		return ".annex.txt"
	case "text", "txt", "asn1":
		return ".txt"
	case "der":
		return ".der"
	default:
		if mode == "compile" {
			return ".der"
		}
		return ".txt"
	}
}

// ensureOutputExt forces the path to end with the correct extension for the format.
// Examples: out.json for JSON, out.tlv for TLV dump, out.der for compile, out.txt for Value Notation.
func ensureOutputExt(path, mode, format string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return path
	}
	want := outputExt(mode, format)
	// Normalize common wrong endings
	lower := strings.ToLower(path)
	// Strip accidental double suffixes like .json.txt / .tlv.txt / .annex.txt.txt
	for _, wrong := range []string{".json.txt", ".tlv.txt", ".der.txt", ".txt.json", ".txt.tlv", ".annex.txt.txt"} {
		if strings.HasSuffix(lower, wrong) {
			path = path[:len(path)-len(wrong)] + want
			return path
		}
	}
	// Compound extension .annex.txt
	if want == ".annex.txt" {
		if strings.HasSuffix(lower, ".annex.txt") {
			return path
		}
		// Strip trailing known ext then append .annex.txt
		for _, suf := range []string{".annex.txt", ".txt", ".json", ".tlv", ".der", ".asn1", ".asn", ".pem", ".bin", ".out", ".log"} {
			if strings.HasSuffix(lower, suf) {
				return path[:len(path)-len(suf)] + want
			}
		}
		if strings.HasSuffix(lower, ".rename2der") {
			return path[:len(path)-len(".rename2der")] + want
		}
		return path + want
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == want {
		return path
	}
	// Replace known output/input extensions; otherwise append
	switch ext {
	case ".txt", ".json", ".tlv", ".der", ".asn1", ".asn", ".pem", ".bin", ".out", ".log":
		// if path ends with .annex.txt, strip full compound
		if strings.HasSuffix(lower, ".annex.txt") {
			return path[:len(path)-len(".annex.txt")] + want
		}
		return strings.TrimSuffix(path, filepath.Ext(path)) + want
	case ".rename2der":
		return path[:len(path)-len(".rename2der")] + want
	case "":
		return path + want
	default:
		// Unknown extension: still replace so format matches content
		return strings.TrimSuffix(path, filepath.Ext(path)) + want
	}
}

func profileBaseName(input string) string {
	base := filepath.Base(input)
	lower := strings.ToLower(base)
	// strip multi-part and known suffixes (longest first)
	for _, suf := range []string{
		".rename2der",
		"_decode_tlv.txt", "_decode.json", "_decode.txt", "_tlv.txt",
		".annex.txt", ".tlv.txt", ".json", ".tlv", ".der", ".pem", ".bin", ".txt", ".asn1", ".asn", ".cer",
	} {
		if strings.HasSuffix(lower, suf) {
			base = base[:len(base)-len(suf)]
			lower = strings.ToLower(base)
			break
		}
	}
	// strip leftover single extension
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	// strip trailing _decode / _tlv name markers
	for _, suf := range []string{"_decode_tlv", "_decode", "_tlv"} {
		if strings.HasSuffix(strings.ToLower(base), suf) {
			base = base[:len(base)-len(suf)]
		}
	}
	return base
}

func defaultOutPath(input, mode, format string) string {
	base := profileBaseName(input)
	dir := filepath.Dir(input)
	ext := outputExt(mode, format)
	switch mode {
	case "compile":
		return filepath.Join(dir, base+ext)
	case "export":
		return filepath.Join(dir, base+ext)
	case "decode":
		// keep decode marker in basename for clarity
		switch strings.ToLower(format) {
		case "json":
			return filepath.Join(dir, base+"_decode"+ext)
		case "tlv":
			return filepath.Join(dir, base+"_decode"+ext)
		default:
			return filepath.Join(dir, base+"_decode"+ext)
		}
	default:
		return filepath.Join(dir, base+ext)
	}
}

// convertProfile runs the integrated engine (no external process).
func convertProfile(input, output, mode, format string, verbose bool) ConvertResult {
	if input == "" {
		return ConvertResult{OK: false, Message: "input path is required"}
	}
	if _, err := os.Stat(input); err != nil {
		return ConvertResult{OK: false, Message: fmt.Sprintf("input not found: %v", err)}
	}
	if mode == "" {
		mode = "export"
	}
	if format == "" {
		format = "text"
	}
	if output == "" {
		output = defaultOutPath(input, mode, format)
	}
	// Always force correct extension for the selected format (json→.json, tlv→.tlv, der→.der, text→.txt)
	output = ensureOutputExt(output, mode, format)

	var log strings.Builder
	log.WriteString(fmt.Sprintf("Engine: integrated esim (no external backend)\n"))
	log.WriteString(fmt.Sprintf("Mode: %s  Format: %s\n", mode, format))
	log.WriteString(fmt.Sprintf("Input: %s\n", input))
	log.WriteString(fmt.Sprintf("Output: %s\n", output))

	// Annex C side-by-side: ASN.1 Value Notation | DER TLV (per PE)
	formatLower := strings.ToLower(format)
	if (mode == "export" || mode == "decode") &&
		(formatLower == "annex" || formatLower == "annexc" || formatLower == "sidebyside" || formatLower == "side-by-side") {
		p, inFmt, err := loadProfileAuto(input)
		if err != nil {
			return ConvertResult{OK: false, Message: "decode failed: " + err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Detected input format: %s\n", inFmt))
		log.WriteString(fmt.Sprintf("Loaded profile ICCID=%s elements=%d\n", p.GetICCID(), len(p.Elements)))
		doc, err := esim.BuildAnnexCDocument(p)
		if err != nil {
			return ConvertResult{OK: false, Message: "annex-c view failed: " + err.Error(), Log: log.String()}
		}
		content := []byte(doc.Text)
		preview := doc.Text
		if len(preview) > 6000 {
			preview = preview[:6000] + "\n… [truncated]"
		}
		if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		if err := os.WriteFile(output, content, 0o644); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Wrote Annex C side-by-side view %d bytes (%d PE sections)\n", len(content), len(doc.Sections)))
		return ConvertResult{
			OK: true, Message: "Annex C side-by-side view succeeded", Output: output, Bytes: len(content),
			Log: log.String(), Preview: preview, ICCID: p.GetICCID(), Elements: len(p.Elements), InFormat: inFmt,
			ViewMode: "annex", ASN1Pane: doc.ASN1Pane, TLVPane: doc.TLVPane,
		}
	}

	// TLV hex dump: prefer raw DER/PEM bytes (FAE structure view)
	if (mode == "export" || mode == "decode") && formatLower == "tlv" {
		raw, inFmt, err := loadRawBinary(input)
		if err != nil {
			return ConvertResult{OK: false, Message: "load binary failed: " + err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Detected input format: %s\n", inFmt))
		log.WriteString(fmt.Sprintf("Raw DER size: %d bytes\n", len(raw)))
		text := esim.FormatTLVHexDump(raw)
		content := []byte(text)
		preview := text
		if len(preview) > 4000 {
			preview = preview[:4000] + "\n… [truncated]"
		}
		// Best-effort ICCID/element count from profile parse
		iccid := ""
		elements := 0
		if p, _, perr := loadProfileAuto(input); perr == nil && p != nil {
			iccid = p.GetICCID()
			elements = len(p.Elements)
			log.WriteString(fmt.Sprintf("Profile ICCID=%s elements=%d\n", iccid, elements))
		}
		if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		if err := os.WriteFile(output, content, 0o644); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Wrote TLV dump %d bytes\n", len(content)))
		return ConvertResult{
			OK: true, Message: "TLV hex dump succeeded", Output: output, Bytes: len(content),
			Log: log.String(), Preview: preview, ICCID: iccid, Elements: elements, InFormat: inFmt,
		}
	}

	// Compile: text → DER
	if mode == "compile" {
		p, inFmt, err := loadProfileAuto(input)
		if err != nil {
			return ConvertResult{OK: false, Message: "parse failed: " + err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Detected input format: %s\n", inFmt))
		data, err := esim.EncodeProfile(p)
		if err != nil {
			return ConvertResult{OK: false, Message: "encode failed: " + err.Error(), Log: log.String()}
		}
		if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		if err := os.WriteFile(output, data, 0o644); err != nil {
			return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
		}
		log.WriteString(fmt.Sprintf("Wrote DER %d bytes, elements=%d\n", len(data), len(p.Elements)))
		return ConvertResult{
			OK: true, Message: "Compile succeeded", Output: output, Bytes: len(data),
			Log: log.String(), ICCID: p.GetICCID(), Elements: len(p.Elements), InFormat: inFmt,
		}
	}

	// Export / decode: DER or PEM (or ASN.1 text) binary profile packages
	p, inFmt, err := loadProfileAuto(input)
	if err != nil {
		return ConvertResult{OK: false, Message: "decode failed: " + err.Error(), Log: log.String()}
	}
	log.WriteString(fmt.Sprintf("Detected input format: %s\n", inFmt))
	log.WriteString(fmt.Sprintf("Loaded profile ICCID=%s elements=%d\n", p.GetICCID(), len(p.Elements)))

	var content []byte
	var preview string

	switch {
	case mode == "export" && format == "text":
		text := esim.GenerateValueNotation(p)
		content = []byte(text)
		if len(text) > 4000 {
			preview = text[:4000] + "\n… [truncated]"
		} else {
			preview = text
		}
	case mode == "export" && format == "json":
		// Full JSON: summary + every PE + embedded ASN.1 text
		j, err := esim.ExportFullJSONWithSource(p, input)
		if err != nil {
			return ConvertResult{OK: false, Message: "json export failed: " + err.Error(), Log: log.String()}
		}
		content = j
		if len(j) > 4000 {
			preview = string(j[:4000]) + "\n… [truncated]"
		} else {
			preview = string(j)
		}
	case mode == "decode" && format == "json":
		j, err := esim.ExportFullJSONWithSource(p, input)
		if err != nil {
			return ConvertResult{OK: false, Message: "json export failed: " + err.Error(), Log: log.String()}
		}
		content = j
		if len(j) > 4000 {
			preview = string(j[:4000]) + "\n… [truncated]"
		} else {
			preview = string(j)
		}
	case mode == "decode" && format == "text":
		var text string
		if verbose {
			text = esim.DetailedReport(p)
		} else {
			text = p.Summary()
		}
		content = []byte(text)
		preview = text
	default:
		return ConvertResult{OK: false, Message: fmt.Sprintf("unsupported mode/format: %s/%s", mode, format), Log: log.String()}
	}

	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
	}
	if err := os.WriteFile(output, content, 0o644); err != nil {
		return ConvertResult{OK: false, Message: err.Error(), Log: log.String()}
	}
	log.WriteString(fmt.Sprintf("Wrote %d bytes\n", len(content)))

	return ConvertResult{
		OK: true, Message: "Conversion succeeded", Output: output, Bytes: len(content),
		Log: log.String(), Preview: preview, ICCID: p.GetICCID(), Elements: len(p.Elements),
		InFormat: inFmt,
	}
}
