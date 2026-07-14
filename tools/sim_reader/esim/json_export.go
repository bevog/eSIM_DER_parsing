package esim

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// FullProfileDocument is a complete JSON export of a profile package.
// It is intentionally much richer than the thin summary used by CLI --json.
type FullProfileDocument struct {
	Format            string                 `json:"format"`
	Source            string                 `json:"source,omitempty"`
	Summary           map[string]interface{} `json:"summary"`
	ElementCount      int                    `json:"elementCount"`
	Elements          []FullProfileElement   `json:"elements"`
	ASN1ValueNotation string                 `json:"asn1ValueNotation"`
}

// FullProfileElement is one PE with structured value (bytes as lowercase hex).
type FullProfileElement struct {
	Index  int         `json:"index"`
	Tag    int         `json:"tag"`
	Name   string      `json:"name"`
	Value  interface{} `json:"value,omitempty"`
	RawHex string      `json:"rawHex,omitempty"`
}

// ExportFullJSON returns a full JSON document for the profile.
// Compared with the thin CLI summary, this includes every decoded PE value
// and the complete ASN.1 Value Notation text (same content as esim export).
func ExportFullJSON(p *Profile) ([]byte, error) {
	return ExportFullJSONWithSource(p, "")
}

// ExportFullJSONWithSource is ExportFullJSON with an optional source path note.
func ExportFullJSONWithSource(p *Profile, source string) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("nil profile")
	}
	doc := FullProfileDocument{
		Format:            "eUICC-ProfilePackage-full-v1",
		Source:            source,
		Summary:           BuildRichSummary(p),
		ElementCount:      len(p.Elements),
		Elements:          make([]FullProfileElement, 0, len(p.Elements)),
		ASN1ValueNotation: GenerateValueNotation(p),
	}
	for i, el := range p.Elements {
		item := FullProfileElement{
			Index: i + 1,
			Tag:   el.Tag,
			Name:  GetProfileElementName(el.Tag),
			Value: NormalizeForJSON(el.Value),
		}
		if len(el.RawBytes) > 0 {
			item.RawHex = hex.EncodeToString(el.RawBytes)
		}
		doc.Elements = append(doc.Elements, item)
	}
	return json.MarshalIndent(doc, "", "  ")
}

// BuildRichSummary builds a decode-summary style object (ICCID, keys, PINs, RFM, …).
func BuildRichSummary(p *Profile) map[string]interface{} {
	maj, min := p.GetVersion()
	summary := map[string]interface{}{
		"version": map[string]int{
			"major": maj,
			"minor": min,
		},
		"profileType":  p.GetProfileType(),
		"iccid":        p.GetICCID(),
		"imsi":         p.GetIMSI(),
		"algorithm":    p.GetAlgorithmName(),
		"hasUSIM":      p.HasUSIM(),
		"hasISIM":      p.HasISIM(),
		"hasCSIM":      p.HasCSIM(),
		"elementCount": len(p.Elements),
	}

	if ki := p.GetKi(); len(ki) > 0 {
		summary["ki"] = hex.EncodeToString(ki)
	}
	if opc := p.GetOPC(); len(opc) > 0 {
		summary["opc"] = hex.EncodeToString(opc)
	}
	if aid := p.GetUSIMAID(); len(aid) > 0 {
		summary["usimAid"] = hex.EncodeToString(aid)
	}
	if aid := p.GetISIMAID(); len(aid) > 0 {
		summary["isimAid"] = hex.EncodeToString(aid)
	}
	if pin := p.GetPIN1(); pin != "" {
		summary["pin1"] = pin
	}
	if pin := p.GetPIN2(); pin != "" {
		summary["pin2"] = pin
	}
	if puk := p.GetPUK1(); puk != "" {
		summary["puk1"] = puk
	}
	if adm := p.GetADM1(); adm != "" {
		summary["adm1"] = adm
	}

	if p.Header != nil && p.Header.MandatoryServices != nil {
		summary["mandatoryServices"] = NormalizeForJSON(p.Header.MandatoryServices)
	}
	if p.Header != nil && len(p.Header.MandatoryGFSTEList) > 0 {
		summary["mandatoryGFSTEList"] = NormalizeForJSON(p.Header.MandatoryGFSTEList)
	}

	// Security domains
	if len(p.SecurityDomains) > 0 {
		sds := make([]map[string]interface{}, 0, len(p.SecurityDomains))
		for _, sd := range p.SecurityDomains {
			if sd == nil {
				continue
			}
			entry := map[string]interface{}{}
			if sd.Instance != nil && len(sd.Instance.InstanceAID) > 0 {
				entry["aid"] = hex.EncodeToString(sd.Instance.InstanceAID)
			}
			sds = append(sds, entry)
		}
		summary["securityDomains"] = sds
	}

	// RFM
	if len(p.RFM) > 0 {
		rfms := make([]map[string]interface{}, 0, len(p.RFM))
		for _, r := range p.RFM {
			if r == nil {
				continue
			}
			entry := map[string]interface{}{}
			if len(r.InstanceAID) > 0 {
				entry["aid"] = hex.EncodeToString(r.InstanceAID)
			}
			if len(r.TARList) > 0 {
				tars := make([]string, 0, len(r.TARList))
				for _, t := range r.TARList {
					tars = append(tars, hex.EncodeToString(t))
				}
				entry["tarList"] = tars
			}
			rfms = append(rfms, entry)
		}
		summary["rfm"] = rfms
	}

	// Element name list (order)
	names := make([]string, 0, len(p.Elements))
	for _, el := range p.Elements {
		names = append(names, GetProfileElementName(el.Tag))
	}
	summary["elementNames"] = names

	// AKA list
	if len(p.AKAParams) > 0 {
		akas := make([]map[string]interface{}, 0, len(p.AKAParams))
		for _, a := range p.AKAParams {
			if a == nil || a.AlgoConfig == nil {
				continue
			}
			akas = append(akas, map[string]interface{}{
				"algorithmID": a.AlgoConfig.AlgorithmID,
				"ki":          hex.EncodeToString(a.AlgoConfig.Key),
				"opc":         hex.EncodeToString(a.AlgoConfig.OPC),
			})
		}
		if len(akas) > 0 {
			summary["akaParameters"] = akas
		}
	}

	return summary
}

// NormalizeForJSON converts Go values into JSON-friendly structures.
// []byte becomes lowercase hex (not base64) for readability and DER parity.
func NormalizeForJSON(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	// Prefer concrete type switches for common cases
	switch x := v.(type) {
	case []byte:
		if x == nil {
			return nil
		}
		return hex.EncodeToString(x)
	case OID:
		out := make([]int, len(x))
		copy(out, x)
		return out
	case []OID:
		out := make([]interface{}, len(x))
		for i, o := range x {
			out[i] = NormalizeForJSON(o)
		}
		return out
	case string, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return x
	}

	rv := reflect.ValueOf(v)
	return normalizeReflect(rv)
}

func normalizeReflect(rv reflect.Value) interface{} {
	if !rv.IsValid() {
		return nil
	}
	// Unwrap interfaces / pointers
	for rv.Kind() == reflect.Interface || rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		// []byte special-case (after unwrap)
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			b := make([]byte, rv.Len())
			reflect.Copy(reflect.ValueOf(b), rv)
			return hex.EncodeToString(b)
		}
		out := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = normalizeReflect(rv.Index(i))
		}
		return out
	case reflect.Map:
		out := make(map[string]interface{}, rv.Len())
		for _, k := range rv.MapKeys() {
			out[fmt.Sprint(k.Interface())] = normalizeReflect(rv.MapIndex(k))
		}
		return out
	case reflect.Struct:
		t := rv.Type()
		out := make(map[string]interface{}, t.NumField())
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" { // unexported
				continue
			}
			// Skip RawBytes at nested levels in structured view? Keep as hex via []byte.
			name := f.Name
			if tag := f.Tag.Get("json"); tag != "" && tag != "-" {
				name = strings.Split(tag, ",")[0]
				if name == "" || name == "-" {
					continue
				}
			}
			out[name] = normalizeReflect(rv.Field(i))
		}
		return out
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return rv.Interface()
	default:
		// Fallback string
		if rv.CanInterface() {
			return fmt.Sprint(rv.Interface())
		}
		return nil
	}
}

// SummaryText returns the same human-readable summary as esim decode (non-verbose).
func SummaryText(p *Profile) string {
	return p.Summary()
}
