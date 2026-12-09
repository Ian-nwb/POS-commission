package services

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/catalog/internal/dto"
	"pos/api/modules/catalog/internal/models"
)

func (s *Service) Promos(ctx context.Context) ([]models.Promo, error) {
	return s.repo.Promos.All(ctx, bson.M{}, bson.D{{Key: "starts_at", Value: -1}, {Key: "name", Value: 1}})
}

func (s *Service) SavePromo(ctx context.Context, id *bson.ObjectID, in dto.Promo) (models.Promo, error) {
	if in.Method == "percent" && in.Value > 10000 {
		return models.Promo{}, apperror.Field("value", "A percentage can't be more than 100%.")
	}
	if len(in.ProductIDs)+len(in.CategoryIDs) == 0 {
		return models.Promo{}, apperror.Field("product_ids", "Choose at least one product or category.")
	}
	productIDs, _ := database.IDs(in.ProductIDs) // validated as ObjectIDs by the DTO
	categoryIDs, _ := database.IDs(in.CategoryIDs)
	branchIDs, _ := database.IDs(in.BranchIDs)
	if n, err := s.repo.Products.C.CountDocuments(ctx, bson.M{"_id": bson.M{"$in": productIDs}}); err != nil || int(n) != len(productIDs) {
		return models.Promo{}, orField(err, "product_ids", "Unknown product.")
	}
	if n, err := s.repo.Categories.C.CountDocuments(ctx, bson.M{"_id": bson.M{"$in": categoryIDs}}); err != nil || int(n) != len(categoryIDs) {
		return models.Promo{}, orField(err, "category_ids", "Unknown category.")
	}
	if len(in.BranchIDs) > 0 {
		found, err := s.org.Branches(ctx, in.BranchIDs)
		if err != nil || len(found) != len(in.BranchIDs) {
			return models.Promo{}, orField(err, "branch_ids", "Unknown branch.")
		}
	}

	t := now()
	p := models.Promo{ID: bson.NewObjectID(), CreatedAt: t}
	var before *models.Promo
	if id != nil {
		cur, err := s.repo.Promos.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return p, apperror.NotFound("Promo")
		}
		if err != nil {
			return p, err
		}
		before, p = &cur, cur
	}
	p.Name, p.Method, p.Value, p.Active = in.Name, in.Method, in.Value, in.Active
	p.ProductIDs, p.CategoryIDs, p.BranchIDs = productIDs, categoryIDs, branchIDs
	p.StartsAt, p.EndsAt, p.UpdatedAt = in.StartsAt.UTC(), in.EndsAt.UTC(), t
	return p, s.db.Tx(ctx, func(ctx context.Context) error {
		if id == nil {
			if err := s.repo.Promos.Insert(ctx, p); err != nil {
				return err
			}
		} else if err := s.repo.Promos.Replace(ctx, p.ID, p); err != nil {
			return err
		}
		if err := s.bus.Publish(ctx, EventPromoChanged, bson.M{"promo_id": p.ID.Hex()}); err != nil {
			return err
		}
		return s.audit.Record(ctx, action("promo", id), "promo", p.ID.Hex(), before, p)
	})
}

// orField returns err if set, else a field error.
func orField(err error, field, msg string) error {
	if err != nil {
		return err
	}
	return apperror.Field(field, msg)
}
