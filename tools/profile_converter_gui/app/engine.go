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

func defaultOutPath(input, mode, format string) string {
	base := filepath.Base(input)
	lower := strings.ToLower(base)
	// strip known multi-suffixes and format extensions
	for _, suf := range []string{".rename2der", ".der", ".pem", ".bin", ".txt", ".asn1", ".asn", ".json"} {
		if strings.HasSuffix(lower, suf) {
			base = base[:len(base)-len(suf)]
			lower = strings.ToLower(base)
			break
		}
	}
	// strip leftover single extension if still present
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	dir := filepath.Dir(input)
	switch mode {
	case "compile":
		return filepath.Join(dir, base+".der")
	case "export":
		if format == "json" {
			return filepath.Join(dir, base+".json")
		}
		if format == "hexdump" {
			return filepath.Join(dir, base+".hex")
		}
		return filepath.Join(dir, base+".txt")
	case "decode":
		if format == "json" {
			return filepath.Join(dir, base+"_decode.json")
		}
		if format == "hexdump" {
			return filepath.Join(dir, base+"_decode.hex")
		}
		return filepath.Join(dir, base+"_decode.txt")
	default:
		return filepath.Join(dir, base+".out")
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

	var log strings.Builder
	log.WriteString(fmt.Sprintf("Engine: integrated esim (no external backend)\n"))
	log.WriteString(fmt.Sprintf("Mode: %s  Format: %s\n", mode, format))
	log.WriteString(fmt.Sprintf("Input: %s\n", input))
	log.WriteString(fmt.Sprintf("Output: %s\n", output))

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
	case format == "hexdump":
		// for simplicity, just re-encode profile and format it:
		derData, err := esim.EncodeProfile(p)
		if err != nil {
			return ConvertResult{OK: false, Message: "hexdump encode failed: " + err.Error(), Log: log.String()}
		}
		text := esim.FormatHexdump(derData)
		content = []byte(text)
		if len(text) > 4000 {
			preview = text[:4000] + "\n… [truncated]"
		} else {
			preview = text
		}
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
