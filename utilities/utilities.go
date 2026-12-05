package utilities

import (
	"fmt"
	"math/rand"

	gofakeit "github.com/brianvoe/gofakeit/v7"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// GenerateDiscriminator generates a random 4-digit discriminator as a string
func GenerateDiscriminator() string {
	return fmt.Sprintf("%04d", rand.Intn(10000))
}

func GenerateRandomName() string {
	return fmt.Sprintf(
		"%s%s",
		cases.Title(language.English).String(gofakeit.AdjectiveDescriptive()),
		cases.Title(language.English).String(gofakeit.Animal()),
	)
}
