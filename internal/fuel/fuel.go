// Package fuel describes the fuel types sold in France.
package fuel

import "strings"

// Fuel is a canonical fuel type exposed by the API.
type Fuel struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Short string `json:"short"`
}

// All is the ordered list of supported fuels.
var All = []Fuel{
	{Code: "gazole", Label: "Gazole", Short: "Gazole"},
	{Code: "sp95", Label: "SP95", Short: "SP95"},
	{Code: "sp98", Label: "SP98", Short: "SP98"},
	{Code: "e10", Label: "SP95-E10", Short: "E10"},
	{Code: "e85", Label: "E85", Short: "E85"},
	{Code: "gplc", Label: "GPLc", Short: "GPLc"},
}

var byCode = func() map[string]Fuel {
	m := make(map[string]Fuel, len(All))
	for _, f := range All {
		m[f.Code] = f
	}
	return m
}()

// Normalize lowercases and trims a fuel code.
func Normalize(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

// Valid reports whether code is a supported fuel.
func Valid(code string) bool {
	_, ok := byCode[Normalize(code)]
	return ok
}

// Lookup returns the fuel for code and whether it exists.
func Lookup(code string) (Fuel, bool) {
	f, ok := byCode[Normalize(code)]
	return f, ok
}
