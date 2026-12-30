package repository

import (
	"context"

	"gorm.io/gorm"

	"dragonforge/gen/api/card"
	"dragonforge/pkg/model"
)

// AddRelation добавляет одну исходящую связь без замены соседей и полей карточки.
// На холсте одна пара отображается одной линией, в том числе при обратном выборе.
func (r *cardRepository) AddRelation(ctx context.Context, req *card.AddRelationRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	source, target := req.GetSourceId(), req.GetTargetId()
	if source <= 0 || target <= 0 {
		return nil, Invalidf("positive card ids required")
	}
	if source == target {
		return nil, ErrSelfRelated
	}

	var result model.Card
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Проверка и вставка в одном выражении исключают потерю параллельной правки.
		insert := tx.Exec(`
            INSERT INTO card_related (card_id, related_id)
            SELECT ?, ?
            WHERE (SELECT COUNT(*) FROM cards WHERE id IN (?, ?)) = 2
              AND NOT EXISTS (SELECT 1 FROM card_related WHERE card_id = ? AND related_id = ?)
            ON CONFLICT DO NOTHING`, source, target, source, target, target, source)
		if insert.Error != nil {
			return Wrap(insert.Error, "add card relation")
		}
		if insert.RowsAffected == 0 {
			var count int64
			if err := tx.Model(&model.Card{}).Where("id IN ?", []int32{source, target}).Count(&count).Error; err != nil {
				return Wrap(err, "check related cards")
			}
			if count != 2 {
				return ErrRelatedNotFound
			}
			return ErrAlreadyExists
		}
		return r.preload(tx).First(&result, source).Error
	})
	if err != nil {
		return nil, err
	}
	return cardToProto(&result), nil
}
