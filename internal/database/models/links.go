package models

type Link struct {
	ShortUrl string `db:"short_url"`
	FullUrl  string `db:"full_url"`
}
