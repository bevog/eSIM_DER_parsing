package esim

// Field naming / value style for Annex C line correlation (tag → ASN.1 label).
// Keys are context-specific tag numbers unless noted.

type annexStyle int

const (
	styleAuto annexStyle = iota // pick from content (int/hex/string/null)
	styleInt
	styleHex
	styleUTF8
	styleNull     // empty value → "name NULL"
	styleOID      // OBJECT IDENTIFIER content
	styleOpen     // constructed open "name {"
	styleSequence // universal SEQUENCE wrapper "{ ... }"
	styleRaw      // show hex value only
)

type annexField struct {
	Name   string
	Style  annexStyle
	Child  *annexSchema // for constructed
	// When true, child items under this constructed use ListItem (SEQUENCE OF).
	ListItem *annexField
}

// annexSchema maps tag numbers to fields. Context-specific by default.
// Universal tags use key with high bit markers via univKey.
type annexSchema struct {
	// Context-specific FullTag → field
	Ctx map[int]*annexField
	// Universal tag number (e.g. 6=OID, 16=SEQUENCE) → field
	Univ map[int]*annexField
	// Application FullTag → field
	App map[int]*annexField
	// Default for unknown constructed children
	DefaultOpen string
}

func (s *annexSchema) lookup(class int, tagNum int) *annexField {
	if s == nil {
		return nil
	}
	switch class {
	case 0: // universal
		if s.Univ != nil {
			return s.Univ[tagNum]
		}
	case 1: // application
		if s.App != nil {
			return s.App[tagNum]
		}
	case 2: // context
		if s.Ctx != nil {
			return s.Ctx[tagNum]
		}
	}
	return nil
}

// --- reusable schemas ---

func schemaPEHeader() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "mandated", Style: styleNull},
			1: {Name: "identification", Style: styleInt},
		},
	}
}

func schemaMandatoryServices() *annexSchema {
	names := map[int]string{
		0: "contactless", 1: "usim", 2: "isim", 3: "csim",
		4: "milenage", 5: "tuak128", 6: "cave",
		7: "gba-usim", 8: "gba-isim", 9: "mbms", 10: "eap",
		11: "javacard", 12: "multos",
		13: "multiple-usim", 14: "multiple-isim", 15: "multiple-csim",
		16: "tuak256", 17: "usim-test-algorithm", 18: "ber-tlv",
		19: "dfLink", 20: "cat-tp", 21: "get-identity",
		22: "profile-a-x25519", 23: "profile-b-p256",
		24: "suciCalculatorApi", 25: "dns-resolution", 26: "scp11ac",
		27: "scp11c-authorization-mechanism", 28: "s16mode", 29: "eaka",
	}
	ctx := make(map[int]*annexField, len(names))
	for k, n := range names {
		ctx[k] = &annexField{Name: n, Style: styleNull}
	}
	return &annexSchema{Ctx: ctx}
}

func schemaOIDList() *annexSchema {
	return &annexSchema{
		Univ: map[int]*annexField{
			6: {Name: "", Style: styleOID}, // bare OID as list item
		},
	}
}

func schemaProfileHeader() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "major-version", Style: styleInt},
			1: {Name: "minor-version", Style: styleInt},
			2: {Name: "profileType", Style: styleUTF8},
			3: {Name: "iccid", Style: styleHex},
			4: {Name: "pol", Style: styleHex},
			5: {Name: "eUICC-Mandatory-services", Style: styleOpen, Child: schemaMandatoryServices()},
			6: {Name: "eUICC-Mandatory-GFSTEList", Style: styleOpen, Child: schemaOIDList()},
			7: {Name: "connectivityParameters", Style: styleHex},
			8: {Name: "eUICC-Mandatory-AIDs", Style: styleOpen, Child: schemaMandatoryAIDs()},
			9: {Name: "iotOptions", Style: styleOpen, Child: &annexSchema{
				Ctx: map[int]*annexField{0: {Name: "pix", Style: styleHex}},
			}},
		},
	}
}

func schemaMandatoryAIDs() *annexSchema {
	return &annexSchema{
		Univ: map[int]*annexField{
			16: { // SEQUENCE
				Name:  "",
				Style: styleOpen,
				Child: &annexSchema{
					Ctx: map[int]*annexField{
						0: {Name: "aid", Style: styleHex},
						1: {Name: "version", Style: styleHex},
					},
				},
			},
		},
	}
}

// fcpLeafFields are primitive FCP / FileDescriptor-ish context tags (no recursion).
func fcpLeafFields() map[int]*annexField {
	return map[int]*annexField{
		2:  {Name: "fileDescriptor", Style: styleHex},
		3:  {Name: "fileID", Style: styleHex},
		4:  {Name: "dfName", Style: styleHex},
		5:  {Name: "proprietaryEFInfo", Style: styleHex},
		8:  {Name: "shortEFID", Style: styleHex},
		10: {Name: "lifeCycleStatusInteger", Style: styleInt},
		11: {Name: "securityAttributesReferenced", Style: styleHex},
		12: {Name: "efFileSize", Style: styleHex},
		17: {Name: "pinStatusTemplateDO", Style: styleHex},
		// Also common short tags used inside nested descriptors
		0: {Name: "fileDescriptor", Style: styleHex}, // sometimes [0]
		1: {Name: "fileID", Style: styleHex},
	}
}

func schemaFileDescriptor() *annexSchema {
	// Common FCP / FileDescriptor-ish context tags (best-effort labels).
	// Do NOT nest schemaFileDescriptor inside itself (would recurse infinitely).
	return &annexSchema{
		Ctx: fcpLeafFields(),
		// APPLICATION tags seen in FCP (0x62 createFCP) — children use leaf map only
		App: map[int]*annexField{
			2: {Name: "createFCP", Style: styleOpen, Child: &annexSchema{Ctx: fcpLeafFields()}},
		},
	}
}

func schemaElementaryFile() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "fileDescriptor", Style: styleOpen, Child: schemaFileDescriptor()},
			1: {Name: "fillFileContent", Style: styleHex},
			2: {Name: "fillFileOffset", Style: styleInt},
			3: {Name: "fileID", Style: styleHex},
		},
	}
}

func schemaFile() *annexSchema {
	// File CHOICE inside PE templates — many context tags; label generically with map for common
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "doNotCreate", Style: styleNull},
			1: {Name: "fileDescriptor", Style: styleOpen, Child: schemaFileDescriptor()},
			2: {Name: "fillFileContent", Style: styleHex},
			3: {Name: "fillFileOffset", Style: styleInt},
			// nested EF structures often reuse EF schema
		},
	}
}

func schemaMF() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "mf-header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "templateID", Style: styleOID},
			2: {Name: "mf", Style: styleOpen, Child: schemaFile()},
			3: {Name: "ef-pl", Style: styleOpen, Child: schemaElementaryFile()},
			4: {Name: "ef-iccid", Style: styleOpen, Child: schemaElementaryFile()},
			5: {Name: "ef-dir", Style: styleOpen, Child: schemaElementaryFile()},
			6: {Name: "ef-arr", Style: styleOpen, Child: schemaElementaryFile()},
			7: {Name: "ef-umpc", Style: styleOpen, Child: schemaElementaryFile()},
		},
	}
}

func schemaPINCodes() *annexSchema {
	pinKey := &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "keyReference", Style: styleInt},
			1: {Name: "pinValue", Style: styleHex},
			2: {Name: "unblockingPINReference", Style: styleInt},
			3: {Name: "pinAttributes", Style: styleInt},
			4: {Name: "maxNumOfAttemps-retryNumLeft", Style: styleInt},
		},
	}
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "pin-Header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "pinCodes", Style: styleOpen, Child: &annexSchema{
				// pinconfig CHOICE / SEQUENCE OF
				Ctx: map[int]*annexField{
					0: {Name: "pinconfig", Style: styleOpen, Child: &annexSchema{
						Univ: map[int]*annexField{
							16: {Name: "", Style: styleOpen, Child: pinKey},
						},
					}},
				},
				Univ: map[int]*annexField{
					16: {Name: "", Style: styleOpen, Child: pinKey},
				},
			}},
		},
	}
}

func schemaPUKCodes() *annexSchema {
	pukKey := &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "keyReference", Style: styleInt},
			1: {Name: "pukValue", Style: styleHex},
			2: {Name: "maxNumOfAttemps-retryNumLeft", Style: styleInt},
		},
	}
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "puk-Header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "pukCodes", Style: styleOpen, Child: &annexSchema{
				Univ: map[int]*annexField{
					16: {Name: "", Style: styleOpen, Child: pukKey},
				},
			}},
		},
	}
}

func schemaAKA() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "aka-header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "algorithmID", Style: styleAuto},
			2: {Name: "algorithmOptions", Style: styleHex},
			3: {Name: "key", Style: styleHex},
			4: {Name: "opc", Style: styleHex},
			5: {Name: "sqn", Style: styleHex},
			6: {Name: "sqnOptions", Style: styleHex},
			7: {Name: "sqnDelta", Style: styleHex},
			8: {Name: "sqnAgeLimit", Style: styleHex},
			9: {Name: "algorithmParameters", Style: styleOpen},
		},
	}
}

func schemaSecurityDomain() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "sd-Header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "instance", Style: styleOpen},
			2: {Name: "keyList", Style: styleOpen},
			3: {Name: "sdPersoData", Style: styleOpen},
			4: {Name: "openPersoData", Style: styleOpen},
			5: {Name: "catTpParameters", Style: styleOpen},
		},
	}
}

func schemaApplication() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "app-Header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "loadBlock", Style: styleOpen},
			2: {Name: "instanceList", Style: styleOpen},
		},
	}
}

func schemaRFM() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "rfm-Header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "rfm-adfrfmAccess", Style: styleHex},
			2: {Name: "rfm-adfRFMAccess", Style: styleOpen},
			3: {Name: "tarList", Style: styleOpen},
			4: {Name: "minimumSecurityLevel", Style: styleHex},
			5: {Name: "uiccAccessDomain", Style: styleHex},
			6: {Name: "uiccAdminAccessDomain", Style: styleHex},
		},
	}
}

func schemaEnd() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "end-header", Style: styleOpen, Child: schemaPEHeader()},
		},
	}
}

func schemaGenericFileManagement() *annexSchema {
	return &annexSchema{
		Ctx: map[int]*annexField{
			0: {Name: "gfm-header", Style: styleOpen, Child: schemaPEHeader()},
			1: {Name: "fileManagementCMD", Style: styleOpen, Child: &annexSchema{
				Univ: map[int]*annexField{
					16: {Name: "", Style: styleOpen, Child: schemaFile()},
				},
				// createFCP application 2
				App: map[int]*annexField{
					2: {Name: "createFCP", Style: styleOpen, Child: schemaFileDescriptor()},
				},
				Ctx: map[int]*annexField{
					0: {Name: "filePath", Style: styleHex},
					1: {Name: "createFCP", Style: styleOpen, Child: schemaFileDescriptor()},
					2: {Name: "fillFileContent", Style: styleHex},
					3: {Name: "fillFileOffset", Style: styleInt},
				},
			}},
		},
	}
}

// peContentSchema returns the content schema for a PE choice (inside outer PE tag).
func peContentSchema(choice string) *annexSchema {
	switch choice {
	case "header":
		return schemaProfileHeader()
	case "mf":
		return schemaMF()
	case "pinCodes":
		return schemaPINCodes()
	case "pukCodes":
		return schemaPUKCodes()
	case "akaParameter":
		return schemaAKA()
	case "securityDomain":
		return schemaSecurityDomain()
	case "application":
		return schemaApplication()
	case "rfm":
		return schemaRFM()
	case "end":
		return schemaEnd()
	case "genericFileManagement":
		return schemaGenericFileManagement()
	case "usim", "opt-usim", "isim", "opt-isim", "csim", "opt-csim",
		"telecom", "cd", "phonebook", "gsm-access", "eap",
		"df-5gs", "df-saip", "df-snpn", "df-5gprose", "iot", "opt-iot":
		// Template PE: header + templateID + files
		return &annexSchema{
			Ctx: map[int]*annexField{
				0: {Name: choice + "-header", Style: styleOpen, Child: schemaPEHeader()},
				1: {Name: "templateID", Style: styleOID},
			},
		}
	default:
		return &annexSchema{}
	}
}
