package rest

import (
	"fmt"
	"io"
	"net/http"
	"shortUrlDb/internal/consts"

	"shortUrlDb/internal/database"
)

type Handlers struct {
	store *database.QueryDB
}

func NewHandlers(store *database.QueryDB) *Handlers {
	return &Handlers{store: store}
}

/*
CreateShortUrl метод создания короткой ссылки, в функции объявляем параметры:
- w http.ResponseWriter - интерфейс, который позволяет отправлять HTTP-ответ клиенту.
- r *http.Request - указатель на объект HTTP-запроса.
*/
func (h Handlers) CreateShortUrl(w http.ResponseWriter, r *http.Request) {
	var (
		bodyRequest []byte
		fullUrl     string
	)
	// проверка на метод POST
	if r.Method != http.MethodPost {
		// способ явно сообщить клиенту, что данный HTTP-метод не разрешён на этом URL
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// проверяем тело запроса на пустоту
	if r.Body == nil {
		fmt.Println("Тело запроса не может быть пустым!")
		return
	}

	// читаем тело запроса, при пустом выдаем ошибку
	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// приводим тело запроса к строке
	fullUrl = string(bodyRequest)

	// отдаем ссылку на создание или получаем готовую ссылку
	link, err := h.store.CheckOrCreateLink(fullUrl)

	if err != nil {
		fmt.Println(err)
	}

	// отдаем статус 201
	w.WriteHeader(http.StatusCreated)
	// отдаем короткую ссылку
	_, _ = fmt.Printf(consts.ServerAddr+"%s", link.ShortUrl)
}

func (h Handlers) GetShortUrl(w http.ResponseWriter, r *http.Request) {
	var shortUrl string
	// проверка на метод GET
	if r.Method != http.MethodGet {
		// способ явно сообщить клиенту, что данный HTTP-метод не разрешён на этом URL
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	// берем короткую ссылку
	shortUrl = r.PathValue(consts.ShortUrl)

	// отправляем в функцию для поиска
	link, err := h.store.GetShortLink(shortUrl)

	if err != nil {
		fmt.Println(err)
	}

	// отдаем полную ссылку
	_, _ = fmt.Printf(link.FullUrl)
}
