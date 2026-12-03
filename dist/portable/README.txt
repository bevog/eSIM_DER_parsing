eSIM DER Parsing Tool v2.3.0
===========================

Run: ./eSIM_Profile_Converter   (or double-click the .exe on Windows)

No Python. SAIP/eUICC profile engine is linked inside this program.
Opens a local browser UI for conversion.

Input:  DER, PEM, .rename2der, ASN.1 Value Notation text
Output: Text (Value Notation), full JSON, TLV hex dump (FAE), Annex C, DER

CLI:
  ./eSIM_Profile_Converter -cli -i profile.der -o out.txt -mode export -format text
  ./eSIM_Profile_Converter -cli -i profile.der -o out.json -mode export -format json
  ./eSIM_Profile_Converter -cli -i profile.der -o out.tlv -mode export -format tlv
  ./eSIM_Profile_Converter -cli -i profile.der -o out.annex.txt -mode export -format annex
  ./eSIM_Profile_Converter -cli -i profile.txt -o out.der -mode compile

Samples: samples/
