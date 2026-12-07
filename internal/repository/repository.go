package repository

import (
	"database/sql"
	"encoding/json"

	"github.com/AuraReaper/dev_signal/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

const InsertArticleQuery = `
	INSERT OR IGNORE INTO articles (
        source_type,
        source_key,
        external_id,
        canonical_url,
        title,
        published_at,
        data
    )
    VALUES (?, ?, ?, ?, ?, ?, ?)
`

const GetLatestArticleQuery = `
    SELECT id, source_type, source_key, external_id,
    canonical_url, title, published_at, fetched_at, data
    FROM articles
    WHERE source_type = ?
    ORDER BY id DESC
    LIMIT 1
`

// returns the latest entry
func (r *Repository) GetLatestArticle(sourceType string) (*models.Article, error) {

	var article models.Article
	var storyJSON sql.NullString

	err := r.db.QueryRow(GetLatestArticleQuery, sourceType).Scan(
		&article.ID,
		&article.SourceType,
		&article.SourceKey,
		&article.ExternalID,
		&article.CanonicalURL,
		&article.Title,
		&article.PublishedAt,
		&article.FetchedAt,
		&storyJSON,
	)

	if err != nil {
		return nil, err
	}
	if storyJSON.Valid {
		if err := json.Unmarshal([]byte(storyJSON.String), &article.Story); err != nil {
			return nil, err
		}
	}

	return &article, nil
}
