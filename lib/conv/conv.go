package conv

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// ini akan menjadi library untuk mengubah data dari satu tipe ke tipe lain,
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ini adalah fungsi untuk mengubah string menjadi slug, slug adalah string yang digunakan untuk membuat URL yang ramah SEO, misalnya "Hello World" akan menjadi "hello-world"
func GenerateSlug(input string) string {
	slug := strings.ToLower(input)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	slug = strings.ReplaceAll(slug, ".", "")
	slug = strings.ReplaceAll(slug, ",", "")
	return slug

}
