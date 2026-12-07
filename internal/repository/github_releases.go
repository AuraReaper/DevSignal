package repository

import (
	"encoding/json"
	"strconv"

	"github.com/AuraReaper/dev_signal/internal/models"
)

func (r *Repository) AddReleaseNotes(article *models.Article) error {
	data, err := json.Marshal(article.Story)
	if err != nil {
		return err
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
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	article.ID = strconv.FormatInt(id, 10)

	return nil
}
