package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var ibanPatterns = map[string]*regexp.Regexp{
	"AL": regexp.MustCompile(`^AL\d{2}\d{8}[A-Z0-9]{16}$`),
	"AD": regexp.MustCompile(`^AD\d{2}\d{4}[A-Z0-9]{12}$`),
	"AT": regexp.MustCompile(`^AT\d{2}\d{5}[A-Z0-9]{11}$`),
	"BY": regexp.MustCompile(`^BY\d{2}[A-Z0-9]{4}\d{4}[A-Z0-9]{16}$`),
	"BE": regexp.MustCompile(`^BE\d{2}\d{3}\d{7}\d{2}$`),
	"BA": regexp.MustCompile(`^BA\d{2}\d{3}\d{3}\d{8}$`),
	"BG": regexp.MustCompile(`^BG\d{2}[A-Z]{4}\d{4}[A-Z0-9]{14}$`),
	"HR": regexp.MustCompile(`^HR\d{2}\d{7}\d{10}$`),
	"CY": regexp.MustCompile(`^CY\d{2}\d{3}\d{5}[A-Z0-9]{16}$`),
	"CZ": regexp.MustCompile(`^CZ\d{2}\d{4}\d{6}\d{10}$`),
	"DK": regexp.MustCompile(`^DK\d{2}\d{4}\d{9}\d{1}$`),
	"DO": regexp.MustCompile(`^DO\d{2}[A-Z0-9]{4}\d{20}$`),
	"EE": regexp.MustCompile(`^EE\d{2}\d{2}\d{2}\d{11}\d{1}$`),
	"FO": regexp.MustCompile(`^FO\d{2}\d{4}\d{9}\d{1}$`),
	"FI": regexp.MustCompile(`^FI\d{2}\d{6}\d{7}\d{1}$`),
	"FR": regexp.MustCompile(`^FR\d{2}\d{5}\d{5}[A-Z0-9]{11}\d{2}$`),
	"DE": regexp.MustCompile(`^DE\d{2}\d{8}\d{10}$`),
	"GI": regexp.MustCompile(`^GI\d{2}[A-Z]{4}[A-Z0-9]{15}$`),
	"GR": regexp.MustCompile(`^GR\d{2}\d{7}\d{16}$`),
	"GL": regexp.MustCompile(`^GL\d{2}\d{4}\d{9}\d{1}$`),
	"GT": regexp.MustCompile(`^GT\d{2}[A-Z0-9]{4}[A-Z0-9]{20}$`),
	"HU": regexp.MustCompile(`^HU\d{2}\d{3}\d{4}\d{1}\d{15}\d{1}$`),
	"IE": regexp.MustCompile(`^IE\d{2}[A-Z]{4}\d{4}[A-Z0-9]{12}$`),
	"IL": regexp.MustCompile(`^IL\d{2}\d{3}\d{3}\d{13}$`),
	"IS": regexp.MustCompile(`^IS\d{2}\d{4}\d{2}\d{6}\d{10}$`),
	"IT": regexp.MustCompile(`^IT\d{2}[A-Z]\d{5}\d{5}[A-Z0-9]{12}$`),
	"KZ": regexp.MustCompile(`^KZ\d{2}\d{3}[A-Z0-9]{13}$`),
	"XK": regexp.MustCompile(`^XK\d{2}\d{4}\d{10}\d{2}$`),
	"LB": regexp.MustCompile(`^LB\d{2}[A-Z0-9]{4}[A-Z0-9]{20}$`),
	"LI": regexp.MustCompile(`^LI\d{2}\d{5}\d{4}[A-Z0-9]{7}$`),
	"LT": regexp.MustCompile(`^LT\d{2}\d{5}\d{11}$`),
	"LU": regexp.MustCompile(`^LU\d{2}\d{3}[A-Z0-9]{13}$`),
	"MK": regexp.MustCompile(`^MK\d{2}\d{3}[A-Z0-9]{10}\d{2}$`),
	"MT": regexp.MustCompile(`^MT\d{2}[A-Z]{4}\d{5}[A-Z0-9]{18}$`),
	"MR": regexp.MustCompile(`^MR\d{2}\d{5}\d{5}\d{11}\d{2}$`),
	"MU": regexp.MustCompile(`^MU\d{2}[A-Z]{4}\d{2}\d{2}\d{12}\d{3}$`),
	"MC": regexp.MustCompile(`^MC\d{2}\d{5}\d{5}[A-Z0-9]{11}\d{2}$`),
	"MD": regexp.MustCompile(`^MD\d{2}[A-Z0-9]{2}[A-Z0-9]{18}$`),
	"ME": regexp.MustCompile(`^ME\d{2}\d{3}\d{9}\d{2}$`),
	"NL": regexp.MustCompile(`^NL\d{2}[A-Z]{4}\d{10}$`),
	"NO": regexp.MustCompile(`^NO\d{2}\d{4}\d{6}\d{1}$`),
	"PK": regexp.MustCompile(`^PK\d{2}[A-Z0-9]{4}\d{16}$`),
	"PS": regexp.MustCompile(`^PS\d{2}[A-Z0-9]{4}\d{21}$`),
	"PL": regexp.MustCompile(`^PL\d{2}\d{5}\d{5}\d{11}$`),
	"PT": regexp.MustCompile(`^PT\d{2}\d{4}\d{4}\d{11}\d{2}$`),
	"RO": regexp.MustCompile(`^RO\d{2}[A-Z]{4}[A-Z0-9]{16}$`),
	"SM": regexp.MustCompile(`^SM\d{2}[A-Z]\d{5}\d{5}[A-Z0-9]{12}$`),
	"SA": regexp.MustCompile(`^SA\d{2}[A-Z0-9]{2}\d{18}$`),
	"RS": regexp.MustCompile(`^RS\d{2}\d{3}\d{13}\d{2}$`),
	"SC": regexp.MustCompile(`^SC\d{2}[A-Z]{4}\d{2}\d{2}\d{16}\d{3}$`),
	"SK": regexp.MustCompile(`^SK\d{2}\d{4}\d{6}\d{10}$`),
	"SI": regexp.MustCompile(`^SI\d{2}\d{5}\d{8}\d{2}$`),
	"ES": regexp.MustCompile(`^ES\d{2}\d{4}\d{4}\d{1}\d{1}\d{10}$`),
	"SE": regexp.MustCompile(`^SE\d{2}\d{3}\d{16}$`),
	"CH": regexp.MustCompile(`^CH\d{2}\d{5}[A-Z0-9]{12}$`),
	"TN": regexp.MustCompile(`^TN\d{2}\d{2}\d{3}\d{13}\d{2}$`),
	"TR": regexp.MustCompile(`^TR\d{2}\d{5}\d{1}[A-Z0-9]{16}$`),
	"AE": regexp.MustCompile(`^AE\d{2}\d{3}\d{16}$`),
	"GB": regexp.MustCompile(`^GB\d{2}[A-Z]{4}\d{6}\d{8}$`),
	"VA": regexp.MustCompile(`^VA\d{2}\d{3}\d{15}$`),
	"VG": regexp.MustCompile(`^VG\d{2}[A-Z]{4}\d{16}$`),
}

func mod97(digits string) int {
	r := 0
	for _, c := range digits {
		r = (r*10 + int(c-'0')) % 97
	}
	return r
}

func validateIBAN(iban string) (bool, string) {
	// Remove spaces and convert to uppercase
	iban = strings.ToUpper(strings.ReplaceAll(iban, " ", ""))
	
	// Check length
	if len(iban) < 15 || len(iban) > 34 {
		return false, "Invalid length"
	}
	
	// Check format
	if !regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]+$`).MatchString(iban) {
		return false, "Invalid format"
	}
	
	// Get country code
	country := iban[:2]
	
	// Check country code exists
	pattern, ok := ibanPatterns[country]
	if !ok {
		return false, fmt.Sprintf("Unsupported country: %s", country)
	}
	
	// Check pattern
	if !pattern.MatchString(iban) {
		return false, "Invalid pattern for country"
	}
	
	// Move first 4 chars to end
	rearranged := iban[4:] + iban[:4]
	
	// Convert letters to numbers
	var digits string
	for _, c := range rearranged {
		if c >= 'A' && c <= 'Z' {
			digits += fmt.Sprintf("%d", c-'A'+10)
		} else {
			digits += string(c)
		}
	}
	
	// Check mod 97
	if mod97(digits) != 1 {
		return false, "Invalid checksum"
	}
	
	return true, "Valid"
}

func main() {
	var iban string
	rootCmd := &cobra.Command{
		Use:   "ibanvalidator",
		Short: "IBAN Validator and Formatter",
		Run: func(cmd *cobra.Command, args []string) {
			if iban == "" {
				fmt.Println("Please provide an IBAN")
				return
			}
			
			valid, message := validateIBAN(iban)
			if valid {
				fmt.Printf("✅ %s\n", message)
				fmt.Printf("   Country: %s\n", iban[:2])
				fmt.Printf("   Formatted: %s\n", formatIBAN(iban))
			} else {
				fmt.Printf("❌ Invalid IBAN: %s\n", message)
			}
		},
	}
	rootCmd.Flags().StringVarP(&iban, "iban", "i", "", "IBAN to validate")
	rootCmd.MarkFlagRequired("iban")
	rootCmd.Execute()
}

func formatIBAN(iban string) string {
	iban = strings.ToUpper(strings.ReplaceAll(iban, " ", ""))
	var result []rune
	for i, c := range iban {
		if i > 0 && i%4 == 0 {
			result = append(result, ' ')
		}
		result = append(result, c)
	}
	return string(result)
}
