package sms_test

import (
	"reflect"
	"strings"
	"testing"

	"app/models"
	"app/sms"
)

func TestMeasure(t *testing.T) {
	cases := []struct {
		name       string
		text       string
		encoding   models.SMSEncoding
		characters int
		parts      int
	}{
		{"empty", "", models.GSM7, 0, 0},
		{"160 GSM-7 characters", strings.Repeat("a", 160), models.GSM7, 160, 1},
		{"161 GSM-7 characters", strings.Repeat("a", 161), models.GSM7, 161, 2},
		{"306 GSM-7 characters", strings.Repeat("a", 306), models.GSM7, 306, 2},
		{"307 GSM-7 characters", strings.Repeat("a", 307), models.GSM7, 307, 3},
		{"ü ö Ü Ö Ç stay in GSM-7", "Üzüm ve Çörek, öğle", models.UCS2, 19, 1},
		{"Turkish letters in GSM-7", "Üzüm ve Çörek", models.GSM7, 13, 1},
		{"the euro sign counts twice", "10€ indirim", models.GSM7, 12, 1},
		{"brackets count twice", "[KOD]", models.GSM7, 7, 1},
		{"ş forces UCS-2", "Kış indirimi", models.UCS2, 12, 1},
		{"70 UCS-2 characters", "ş" + strings.Repeat("a", 69), models.UCS2, 70, 1},
		{"71 UCS-2 characters", "ş" + strings.Repeat("a", 70), models.UCS2, 71, 2},
		{"134 UCS-2 characters", "ğ" + strings.Repeat("a", 133), models.UCS2, 134, 2},
		{"135 UCS-2 characters", "ğ" + strings.Repeat("a", 134), models.UCS2, 135, 3},
		{"an emoji is two UTF-16 units", "Merhaba 👋", models.UCS2, 10, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			info := sms.Measure(c.text)
			if info.Encoding != c.encoding || info.Characters != c.characters || info.Parts != c.parts {
				t.Errorf("Measure(%q) = %s %d chars %d parts, want %s %d chars %d parts",
					c.text, info.Encoding, info.Characters, info.Parts, c.encoding, c.characters, c.parts)
			}
		})
	}
}

func TestMeasureNamesTheCharactersThatForceUCS2(t *testing.T) {
	info := sms.Measure("Şık ışık")

	if !reflect.DeepEqual(info.NonGSM, []string{"Ş", "ı", "ş"}) {
		t.Errorf("NonGSM = %v", info.NonGSM)
	}
	if !strings.Contains(info.Describe(), "UCS-2 because of Ş ı ş") {
		t.Errorf("Describe() = %q", info.Describe())
	}
}

func TestWorstCaseUsesTheLongestNameAndAnyNonGSMName(t *testing.T) {
	audience := sms.AudienceOf([]string{"Ali", "Mustafa", "Şule"})
	template := sms.Compose("Merhaba {{ad}}, sepetin seni bekliyor.", "Iptal icin RET yazip 3333'e gonderin.")

	info := sms.WorstCase(template, audience)

	if audience.LongestName != "Mustafa" || !audience.NonGSMName {
		t.Errorf("audience = %+v", audience)
	}
	if info.Encoding != models.UCS2 {
		t.Errorf("encoding = %s, want UCS-2 because Şule is in the audience", info.Encoding)
	}
	if want := len("Merhaba Mustafa, sepetin seni bekliyor. Iptal icin RET yazip 3333'e gonderin."); info.Characters != want {
		t.Errorf("characters = %d, want %d", info.Characters, want)
	}
}

func TestWorstCaseWithoutAPlaceholderIgnoresNames(t *testing.T) {
	info := sms.WorstCase("Kampanya basladi", sms.AudienceOf([]string{"Şule"}))

	if info.Encoding != models.GSM7 {
		t.Errorf("encoding = %s, want GSM-7: no name is inserted", info.Encoding)
	}
}

func TestUnknownPlaceholders(t *testing.T) {
	got := sms.UnknownPlaceholders("Merhaba {{ad}} {{soyad}}, kodun {{kod}}. {{eksik")

	if !reflect.DeepEqual(got, []string{"{{soyad}}", "{{kod}}", "{{eksik"}) {
		t.Errorf("UnknownPlaceholders = %v", got)
	}
}
