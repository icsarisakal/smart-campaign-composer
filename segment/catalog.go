package segment

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

type FieldType string

const (
	Number  FieldType = "number"
	Enum    FieldType = "enum"
	Boolean FieldType = "boolean"
)

var operatorsFor = map[FieldType][]Operator{
	Number:  {Eq, Neq, Gt, Gte, Lt, Lte, Between},
	Enum:    {Eq, Neq, In, NotIn},
	Boolean: {Is},
}

// Field is SegmentFieldCatalogDTO. sql is the expression the field compiles to; it is
// never shown to Claude and never taken from a definition.
type Field struct {
	Field       string     `json:"field"`
	Label       string     `json:"label"`
	Type        FieldType  `json:"type"`
	Operators   []Operator `json:"operators"`
	EnumValues  []string   `json:"enum_values,omitempty"`
	Description string     `json:"description,omitempty"`
	sql         string
}

type EventSpec struct {
	EventType string  `json:"event_type"`
	Label     string  `json:"label"`
	Filters   []Field `json:"filters"`
}

type Catalog struct {
	Fields []Field     `json:"fields"`
	Events []EventSpec `json:"events"`
}

// Categories are the product categories that events carry.
var Categories = []string{"elektronik", "moda", "ev-yasam", "kozmetik", "spor", "kitap"}

// Load builds the catalog. City values come from the customers table, so Claude and
// the validator know the exact spellings.
func Load(ctx context.Context) (Catalog, error) {
	cities, err := db.Select[string](ctx, "select distinct city from customers where city is not null order by city")
	if err != nil {
		return Catalog{}, err
	}

	return NewCatalog(cities), nil
}

func NewCatalog(cities []string) Catalog {
	category := field("category", "Ürün kategorisi", Enum, "(e.properties->>'category')", Categories)

	return Catalog{
		Fields: []Field{
			field("age", "Yaş", Number, "s.age", nil),
			field("gender", "Cinsiyet", Enum, "s.gender", []string{string(models.Female), string(models.Male), string(models.Unspecified)}),
			field("city", "Şehir", Enum, "s.city", cities),
			field("language", "Dil", Enum, "s.language", []string{"tr", "en"}),
			described(field("signup_days_ago", "Kayıttan bu yana gün", Number, "(current_date - s.created_at::date)", nil),
				"Days since the customer signed up."),
			field("total_orders", "Toplam sipariş", Number, "s.total_orders", nil),
			described(field("total_spent", "Toplam harcama (TRY)", Number, "s.total_spent", nil), "Lifetime spend in TRY."),
			described(field("avg_order_value", "Ortalama sepet (TRY)", Number, "s.avg_order_value", nil), "Average order value in TRY."),
			described(field("days_since_last_order", "Son siparişten bu yana gün", Number, "s.days_since_last_order", nil),
				"Days since the last order. Customers who never ordered have no value and never match; use has_ordered for them."),
			described(field("last_seen_days_ago", "Son aktiviteden bu yana gün", Number, "(current_date - s.last_seen_at::date)", nil),
				"Days since the last event of any kind. Customers without any event never match."),
			described(field("has_ordered", "Hiç sipariş vermiş", Boolean, "(s.total_orders > 0)", nil),
				"false selects customers who never ordered."),
		},
		Events: []EventSpec{
			{EventType: string(models.SessionStart), Label: "Oturum başlattı", Filters: []Field{
				field("device", "Cihaz", Enum, "(e.properties->>'device')", []string{"ios", "android", "web"}),
			}},
			{EventType: string(models.ProductView), Label: "Ürün görüntüledi", Filters: []Field{category}},
			{EventType: string(models.Search), Label: "Arama yaptı", Filters: []Field{category}},
			{EventType: string(models.AddToCart), Label: "Sepete ekledi", Filters: []Field{
				category, field("price", "Fiyat (TRY)", Number, "(e.properties->>'price')::numeric", nil),
			}},
			{EventType: string(models.WishlistAdd), Label: "Favorilere ekledi", Filters: []Field{category}},
			{EventType: string(models.Purchase), Label: "Satın aldı", Filters: []Field{
				category, field("amount", "Sipariş tutarı (TRY)", Number, "(e.properties->>'amount')::numeric", nil),
			}},
		},
	}
}

func field(name, label string, t FieldType, sql string, values []string) Field {
	return Field{Field: name, Label: label, Type: t, Operators: operatorsFor[t], EnumValues: values, sql: sql}
}

func described(f Field, description string) Field {
	f.Description = description
	return f
}

func (c Catalog) event(eventType string) (EventSpec, bool) {
	for _, e := range c.Events {
		if e.EventType == eventType {
			return e, true
		}
	}

	return EventSpec{}, false
}

func find(fields []Field, name string) (Field, bool) {
	for _, f := range fields {
		if f.Field == name {
			return f, true
		}
	}

	return Field{}, false
}
