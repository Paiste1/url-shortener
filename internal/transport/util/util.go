package util

import (
	"crypto/sha256"
	"encoding/base64"
)

/*
ShortenUrl - сокращение ссылки по хэшу
*/
func ShortenUrl(fullUrl string) string {
	// получаем хэш полной ссылки
	hash := sha256.Sum256([]byte(fullUrl))

	// берем первые 6 символов
	short := hash[0:6]

	// кодируем в base64
	encoded := base64.URLEncoding.EncodeToString(short)

	// еще одна проверка на длину
	if len(encoded) > 8 {
		encoded = encoded[:8]
	}

	return encoded
}
