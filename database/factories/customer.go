package factories

import (
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// Customer makes a fake Turkish customer. Names carry Turkish letters on purpose, so SMS
// personalisation exercises the UCS-2 path. Phones are random +905… numbers; the SMS
// provider is a mock, so nothing is ever sent to them.
var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	gender := fake.Pick(models.Female, models.Male)
	first := fake.Pick(maleFirstNames...)
	if gender == models.Female {
		first = fake.Pick(femaleFirstNames...)
	}
	if fake.Boolean(3) {
		gender = models.Unspecified
	}
	last := fake.Pick(lastNames...)

	today := date.Of(fake.Now())
	language := "tr"
	if fake.Boolean(10) {
		language = "en"
	}

	return models.Customer{
		ExternalID: fmt.Sprintf("CUST-%08d", fake.Unique().Number(1, 99_999_999)),
		FirstName:  first,
		LastName:   last,
		Email:      new(fmt.Sprintf("%s.%s.%d@example.com", ascii(first), ascii(last), fake.Number(1, 9_999))),
		Phone:      new(fmt.Sprintf("+905%09d", fake.Number(0, 999_999_999))),
		Gender:     gender,
		BirthDate:  new(fake.DateBetween(today.AddMonths(-12*70), today.AddMonths(-12*18))),
		City:       new(weightedCity(fake)),
		Language:   language,
	}
})

func WithoutEmail(_ *factory.Faker, c *models.Customer) {
	c.Email = nil
}

func WithoutPhone(_ *factory.Faker, c *models.Customer) {
	c.Phone = nil
}

var femaleFirstNames = []string{
	"Ayşe", "Fatma", "Zeynep", "Elif", "Merve", "Büşra", "Gülşen", "Şule", "Özge", "Çiğdem",
	"Derya", "Esra", "Gizem", "İrem", "Selin", "Ebru", "Hülya", "Sevgi", "Tuğba", "Nazlı",
	"Dilek", "Yağmur", "Ece", "Damla", "Pınar", "Gönül", "Şeyma", "Ümran", "Melike", "Ceren",
}

var maleFirstNames = []string{
	"Mehmet", "Mustafa", "Ahmet", "Ali", "Hüseyin", "Hasan", "İbrahim", "İsmail", "Osman", "Yusuf",
	"Murat", "Ömer", "Emre", "Burak", "Çağlar", "Gökhan", "Serkan", "Tolga", "Onur", "Barış",
	"Uğur", "Oğuz", "Kaan", "Deniz", "Can", "Eren", "Şahin", "Erdoğan", "Doğan", "Görkem",
}

var lastNames = []string{
	"Yılmaz", "Kaya", "Demir", "Şahin", "Çelik", "Yıldız", "Yıldırım", "Öztürk", "Aydın", "Özdemir",
	"Arslan", "Doğan", "Kılıç", "Aslan", "Çetin", "Kara", "Koç", "Kurt", "Özkan", "Şimşek",
	"Polat", "Özer", "Güneş", "Aktaş", "Erdem", "Bulut", "Keskin", "Ünal", "Güler", "Tekin",
}

var cities = []struct {
	name   string
	weight int
}{
	{"İstanbul", 30}, {"Ankara", 12}, {"İzmir", 10}, {"Bursa", 7}, {"Antalya", 6}, {"Kocaeli", 5},
	{"Adana", 5}, {"Konya", 5}, {"Gaziantep", 4}, {"Mersin", 4}, {"Kayseri", 3}, {"Eskişehir", 3},
	{"Samsun", 3}, {"Trabzon", 3},
}

func weightedCity(fake *factory.Faker) string {
	total := 0
	for _, city := range cities {
		total += city.weight
	}

	n := fake.Number(1, total)
	for _, city := range cities {
		n -= city.weight
		if n <= 0 {
			return city.name
		}
	}

	return cities[0].name
}

var asciiLetters = strings.NewReplacer(
	"ç", "c", "Ç", "c", "ğ", "g", "Ğ", "g", "ı", "i", "İ", "i",
	"ö", "o", "Ö", "o", "ş", "s", "Ş", "s", "ü", "u", "Ü", "u",
)

func ascii(name string) string {
	return strings.ToLower(asciiLetters.Replace(name))
}
