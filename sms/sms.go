// Package sms measures text messages the way operators bill them: GSM-7 when every
// character is in the GSM 03.38 default alphabet (160 characters, 153 per part when
// split), UCS-2 otherwise (70, 67 per part). ü, ö, Ü, Ö and Ç are in GSM-7; ş, ğ, ı,
// İ, ç, Ş and Ğ are not and turn the whole message into UCS-2.
package sms

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"app/models"
)

const (
	gsmSingle = 160
	gsmPart   = 153
	ucsSingle = 70
	ucsPart   = 67
)

// Placeholder is the only personalisation token messages may use.
const Placeholder = "{{ad}}"

// gsmBasic is the GSM 03.38 default alphabet; each character costs one unit.
var gsmBasic = runeSet("@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
	"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà")

// gsmExtension characters are sent with an escape and cost two units.
var gsmExtension = runeSet("^{}\\[~]|€\f")

// Info is what a message costs: its encoding, length in units of that encoding,
// and the number of parts it is split into.
type Info struct {
	Encoding   models.SMSEncoding `json:"encoding"`
	Characters int                `json:"characters"`
	Parts      int                `json:"parts"`
	// NonGSM lists the characters that forced UCS-2, in order of first use.
	NonGSM []string `json:"non_gsm,omitempty"`
}

// Measure returns the encoding, length and part count of text.
func Measure(text string) Info {
	return measure(text, false)
}

func measure(text string, forceUCS2 bool) Info {
	gsmUnits := 0
	var nonGSM []string
	for _, r := range text {
		switch {
		case gsmBasic[r]:
			gsmUnits++
		case gsmExtension[r]:
			gsmUnits += 2
		default:
			if !slices.Contains(nonGSM, string(r)) {
				nonGSM = append(nonGSM, string(r))
			}
		}
	}

	if len(nonGSM) == 0 && !forceUCS2 {
		return Info{Encoding: models.GSM7, Characters: gsmUnits, Parts: parts(gsmUnits, gsmSingle, gsmPart)}
	}

	units := len(utf16.Encode([]rune(text)))

	return Info{Encoding: models.UCS2, Characters: units, Parts: parts(units, ucsSingle, ucsPart), NonGSM: nonGSM}
}

func parts(units, single, part int) int {
	switch {
	case units == 0:
		return 0
	case units <= single:
		return 1
	default:
		return (units + part - 1) / part
	}
}

// Compose appends the opt-out instruction that every campaign SMS must end with.
func Compose(body, optOut string) string {
	return strings.TrimSpace(body) + " " + strings.TrimSpace(optOut)
}

// Personalize fills the first-name placeholder.
func Personalize(template, firstName string) string {
	return strings.ReplaceAll(template, Placeholder, firstName)
}

// Audience is what personalisation can do to a message's size: the longest first name
// it may receive, and whether any first name in the audience is outside GSM-7.
type Audience struct {
	LongestName string
	NonGSMName  bool
}

// AudienceOf summarises first names for WorstCase.
func AudienceOf(names []string) Audience {
	var a Audience
	for _, name := range names {
		if utf8.RuneCountInString(name) > utf8.RuneCountInString(a.LongestName) {
			a.LongestName = name
		}
		if Measure(name).Encoding == models.UCS2 {
			a.NonGSMName = true
		}
	}

	return a
}

// WorstCase measures the message the most expensive recipient gets: the template
// filled with the longest name, in UCS-2 if any recipient's name needs it.
func WorstCase(template string, audience Audience) Info {
	if !strings.Contains(template, Placeholder) {
		return Measure(template)
	}

	return measure(Personalize(template, audience.LongestName), audience.NonGSMName)
}

// Describe explains a measurement in a sentence, for the correction loop and the UI.
func (i Info) Describe() string {
	text := fmt.Sprintf("%d %s characters, %d part(s)", i.Characters, strings.ToUpper(string(i.Encoding)), i.Parts)
	if len(i.NonGSM) > 0 {
		text += "; UCS-2 because of " + strings.Join(i.NonGSM, " ")
	}

	return text
}

// UnknownPlaceholders returns every {{...}} token other than Placeholder.
func UnknownPlaceholders(text string) []string {
	var unknown []string
	for rest := text; ; {
		start := strings.Index(rest, "{{")
		if start < 0 {
			return unknown
		}
		end := strings.Index(rest[start:], "}}")
		if end < 0 {
			return append(unknown, rest[start:])
		}
		token := rest[start : start+end+2]
		if token != Placeholder {
			unknown = append(unknown, token)
		}
		rest = rest[start+end+2:]
	}
}

func runeSet(chars string) map[rune]bool {
	set := make(map[rune]bool, len(chars))
	for _, r := range chars {
		set[r] = true
	}

	return set
}
