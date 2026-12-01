package repository

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/farhapartex/utube/notification/internal/domain"
)

const emailTemplatesCollection = "email_templates"

type EmailTemplateRepository struct {
	coll *mongo.Collection
}

func NewEmailTemplateRepository(db *mongo.Database) *EmailTemplateRepository {
	return &EmailTemplateRepository{coll: db.Collection(emailTemplatesCollection)}
}

// EnsureIndexes is idempotent and safe to run on every startup.
func (r *EmailTemplateRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "key", Value: 1}},
		Options: options.Index().SetName("uniq_key").SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("email templates: create indexes: %w", err)
	}
	return nil
}

func (r *EmailTemplateRepository) FindByKey(ctx context.Context, key string) (*domain.EmailTemplate, error) {
	var tpl domain.EmailTemplate
	err := r.coll.FindOne(ctx, bson.D{{Key: "key", Value: key}}).Decode(&tpl)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("%w: %s", domain.ErrTemplateNotFound, key)
	}
	if err != nil {
		return nil, fmt.Errorf("email templates: find %s: %w", key, err)
	}
	return &tpl, nil
}

// InsertIfMissing creates the template only when its key does not exist, so edits made in the
// database are never overwritten by defaults. It reports whether a document was inserted.
func (r *EmailTemplateRepository) InsertIfMissing(ctx context.Context, tpl domain.EmailTemplate) (bool, error) {
	res, err := r.coll.UpdateOne(ctx,
		bson.D{{Key: "key", Value: tpl.Key}},
		bson.D{{Key: "$setOnInsert", Value: tpl}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return false, fmt.Errorf("email templates: insert %s: %w", tpl.Key, err)
	}
	return res.UpsertedCount > 0, nil
}
