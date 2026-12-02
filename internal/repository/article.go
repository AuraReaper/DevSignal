package repository

import (
	"database/sql"
	"encoding/json"
	"strconv"

	models "github.com/AuraReaper/dev_signal/internal/models"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}

func (r *ArticleRepository) CreateArticle(article *models.Article) (bool, error) {
	data, err := json.Marshal(article.Story)
	if err != nil {
		return false, err
	}

	query := `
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

	result, err := r.db.Exec(
		query,
		article.SourceType,
		article.SourceKey,
		article.ExternalID,
		article.CanonicalURL,
		article.Title,
		article.PublishedAt,
		string(data),
	)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	if rowsAffected == 0 {
		_, err := r.db.Exec(
			`UPDATE articles SET data = ?, fetched_at = CURRENT_TIMESTAMP
			 WHERE source_type = ? AND source_key = ? AND external_id = ?`,
			string(data),
			article.SourceType,
			article.SourceKey,
			article.ExternalID,
		)
		if err != nil {
			return false, err
		}
		return true, nil
	}

	id, err := result.LastInsertId()
	if err != nil {
		return false, err
	}
	article.ID = strconv.FormatInt(id, 10)

	return true, nil
}

// returns the latest entry
func (r *ArticleRepository) GetLatestArticle() (*models.Article, error) {
	query := `
        		SELECT id, source_type, source_key, external_id,
        		       canonical_url, title, published_at, fetched_at, data
        FROM articles
        ORDER BY id DESC
        LIMIT 1
    `

	var article models.Article
	var storyJSON sql.NullString

	err := r.db.QueryRow(query).Scan(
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
