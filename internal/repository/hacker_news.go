package repository

import (
	"encoding/json"
	"strconv"

	"github.com/AuraReaper/dev_signal/internal/models"
)

func (r *Repository) AddHackerNewsStory(article *models.Article) (bool, error) {
	data, err := json.Marshal(article.Story)
	if err != nil {
		return false, err
	}

	result, err := r.db.Exec(
		InsertArticleQuery,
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
