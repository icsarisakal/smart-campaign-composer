package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "customers", Run: customers, WithoutEvents: true},
}
