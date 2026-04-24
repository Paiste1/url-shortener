package database

import (
	"database/sql"
	"errors"
	"shortUrlDb/internal/database/models"
	"shortUrlDb/internal/transport/util"

	"github.com/jmoiron/sqlx"
)

type QueryDB struct {
	db *sqlx.DB
}

func NewQueryDB(db *sqlx.DB) *QueryDB {
	return &QueryDB{db: db}
}

func (q *QueryDB) CheckOrCreateLink(url string) (*models.Link, error) {
	var link models.Link

	query :=
		`SELECT short_url, full_url FROM links WHERE full_url = $1;`

	// делаем запрос в бд
	err := q.db.Get(&link, query, url)

	if err == sql.ErrNoRows {
		// создаем короткую ссылку, записываем в бд и отдаем пользователю
		shortUrl := util.ShortenUrl(url)

		newLink := &models.Link{
			ShortUrl: shortUrl,
			FullUrl:  url,
		}

		// записываем ссылку
		insertQuery :=
			`INSERT INTO links (short_url, full_url) VALUES ($1, $2);`

		_, insertErr := q.db.Exec(insertQuery, newLink.ShortUrl, newLink.FullUrl)
		if insertErr != nil {
			return nil, errors.New("При создании ссылки произошла ошибка в бд:" + insertErr.Error())
		}
		return newLink, nil
	} else {
		// если ссылка есть, то отдаем ее
		return &link, nil
	}
}

func (q *QueryDB) GetShortLink(shortUrl string) (*models.Link, error) {
	var link models.Link

	query :=
		`SELECT short_url, full_url FROM links WHERE short_url = $1;`

	err := q.db.Get(&link, query, shortUrl)

	if err == sql.ErrNoRows {
		return nil, errors.New("ошибка! такой ссылки не существует")
	}

	return &link, nil
}
