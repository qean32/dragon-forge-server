package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	"dragonforge/gen/api/card"
	authpkg "dragonforge/pkg/auth"
	"dragonforge/pkg/model"
)

type CardRepository interface {
	AddRelation(context.Context, *card.AddRelationRequest) (*card.Card, error)
	Create(context.Context, *card.CreateRequest) (*card.Card, error)
	Get(context.Context, *card.GetRequest) (*card.Card, error)
	GetList(context.Context, *card.GetListRequest) (*card.GetListResponse, error)
	Update(context.Context, *card.UpdateRequest) (*card.Card, error)
	Delete(context.Context, *card.DeleteRequest) (*emptypb.Empty, error)
}

type cardRepository struct {
	db      *gorm.DB
	storage FileStorage
	log     *slog.Logger
}

type CardRepositoryOption func(*cardRepository)

func WithCardLogger(l *slog.Logger) CardRepositoryOption {
	return func(r *cardRepository) {
		if l != nil {
			r.log = l
		}
	}
}

func NewCardRepository(db *gorm.DB, storage FileStorage, opts ...CardRepositoryOption) CardRepository {
	r := &cardRepository{
		db:      db,
		storage: storage,
		log:     slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

var _ CardRepository = (*cardRepository)(nil)

func (r *cardRepository) Create(ctx context.Context, req *card.CreateRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	userId, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, Unauthorizedf("user id from context")
	}

	if a := req.GetAttributes(); a != "" && !json.Valid([]byte(a)) {
		return nil, Invalidf("attributes: invalid json")
	}

	label, err := r.saveFile(ctx, req.GetLabel())
	if err != nil {
		return nil, Wrap(err, "save label")
	}

	gallery, err := r.saveFiles(ctx, req.GetGallery())
	if err != nil {
		_ = r.deleteFile(ctx, label)
		return nil, Wrap(err, "save gallery")
	}

	m := &model.Card{
		CategoryId:    int(req.GetCategoryId()),
		SubCategoryId: int(req.GetSubCategoryId()),
		AuthorId:      userId,
		Name:          req.GetName(),
		SubTitle:      req.GetSubtitle(),
		Description:   req.GetDescription(),
		Label:         label,
		Gallery:       gallery,
		Attributes:    req.GetAttributes(),
	}

	tagIDs := dedupInt32(req.GetTagIds())
	if len(tagIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Tags, tagIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load tags")
		}
		if len(m.Tags) != len(tagIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrTagsNotFound
		}
	}

	relatedIDs := dedupInt32(req.GetRelatedIds())
	if len(relatedIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Related, relatedIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load related")
		}
		if len(m.Related) != len(relatedIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrRelatedNotFound
		}
	}

	compiledPatternIDs := dedupInt32(req.GetComplitedAttributePatternIds())
	if len(compiledPatternIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.ComplitedAttributePatterns, compiledPatternIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load complited attribute patterns")
		}
		if len(m.ComplitedAttributePatterns) != len(compiledPatternIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrComplitedPatternsNotFound
		}
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		r.cleanupFiles(ctx, label, gallery)
		return nil, Wrap(err, "create card")
	}

	return r.reload(ctx, m.Id)
}

func (r *cardRepository) Get(ctx context.Context, req *card.GetRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.Card
	err := r.preload(r.db.WithContext(ctx)).
		First(&m, req.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("card %d", req.GetId())
	}
	if err != nil {
		return nil, Wrap(err, "get card %d", req.GetId())
	}

	return cardToProto(&m), nil
}

func (r *cardRepository) GetList(ctx context.Context, req *card.GetListRequest) (*card.GetListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	skip, take := pageBounds(req.GetSkip(), req.GetTake())

	tagIDs := dedupInt32(req.GetTagIds())
	applyFilters := func(q *gorm.DB) *gorm.DB {
		if req.CategoryId != nil {
			q = q.Where("category_id = ?", req.GetCategoryId())
		}
		if req.SubCategoryId != nil {
			q = q.Where("sub_category_id = ?", req.GetSubCategoryId())
		}
		if req.AuthorId != nil {
			q = q.Where("author_id = ?", req.GetAuthorId())
		}
		if req.Search != nil && req.GetSearch() != "" {
			like := "%" + req.GetSearch() + "%"
			q = q.Where("name LIKE ? OR subtitle LIKE ?", like, like)
		}
		if len(tagIDs) > 0 {
			// Для подсчёта и выдачи проверяем наличие всех выбранных тегов.
			matching := r.db.WithContext(ctx).Table("card_tags").
				Select("card_id").Where("tag_id IN ?", tagIDs).
				Group("card_id").Having("COUNT(DISTINCT tag_id) = ?", len(tagIDs))
			q = q.Where("cards.id IN (?)", matching)
		}
		return q
	}

	countQ := applyFilters(r.db.WithContext(ctx).Model(&model.Card{}))
	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count cards")
	}

	listQ := applyFilters(r.db.WithContext(ctx).Model(&model.Card{}))

	var rows []model.Card
	if err := r.preload(listQ).
		Order("cards.id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list cards")
	}

	out := make([]*card.Card, 0, len(rows))
	for i := range rows {
		out = append(out, cardToProto(&rows[i]))
	}

	return &card.GetListResponse{
		Data:  out,
		Total: int32(total),
	}, nil
}

func (r *cardRepository) Update(ctx context.Context, req *card.UpdateRequest) (_ *card.Card, retErr error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if a := req.GetAttributes(); a != "" && !json.Valid([]byte(a)) {
		return nil, Invalidf("attributes: invalid json")
	}

	var current model.Card
	if err := r.db.WithContext(ctx).
		Select("id", "label", "gallery").
		First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", req.GetId())
		}
		return nil, Wrap(err, "load current card %d", req.GetId())
	}

	var (
		uploadedLabel   string
		uploadedGallery []string
	)
	defer func() {
		if retErr != nil {
			r.cleanupFiles(ctx, uploadedLabel, uploadedGallery)
		}
	}()

	updates := map[string]any{}

	if req.CategoryId != nil {
		updates["category_id"] = int(req.GetCategoryId())
	}
	if req.SubCategoryId != nil {
		updates["sub_category_id"] = int(req.GetSubCategoryId())
	}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Subtitle != nil {
		updates["subtitle"] = req.GetSubtitle()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if a := req.GetAttributes(); a != "" {
		updates["attributes"] = a
	}

	finalLabel := current.Label
	if req.Label != nil && len(req.GetLabel().GetContent()) > 0 {
		url, err := r.saveFile(ctx, req.GetLabel())
		if err != nil {
			return nil, Wrap(err, "save label")
		}
		uploadedLabel = url
		finalLabel = url
		updates["label"] = url
	}

	galleryUpdate, finalGallery, err := r.prepareGallery(ctx, req, current.Gallery, &uploadedGallery)
	if err != nil {
		return nil, err
	}
	if galleryUpdate {
		raw, err := json.Marshal(finalGallery)
		if err != nil {
			return nil, Wrap(err, "marshal gallery")
		}
		updates["gallery"] = string(raw)
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&model.Card{}).
				Where("id = ?", req.GetId()).
				Updates(updates).Error; err != nil {
				return Wrap(err, "update card %d", req.GetId())
			}
		}

		if ids := dedupInt32(req.GetTagIds()); len(ids) > 0 {
			var tags []model.Tag
			if err := tx.Find(&tags, ids).Error; err != nil {
				return Wrap(err, "load tags")
			}
			if len(tags) != len(ids) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Tags").Replace(tags); err != nil {
				return Wrap(err, "replace tags")
			}
		}

		if ids := dedupInt32(req.GetRelatedIds()); len(ids) > 0 {
			for _, id := range ids {
				if int(id) == int(req.GetId()) {
					return ErrSelfRelated
				}
			}
			var related []model.Card
			if err := tx.Find(&related, ids).Error; err != nil {
				return Wrap(err, "load related")
			}
			if len(related) != len(ids) {
				return ErrRelatedNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Related").Replace(related); err != nil {
				return Wrap(err, "replace related")
			}
		}

		if ids := dedupInt32(req.GetComplitedAttributePatternIds()); len(ids) > 0 {
			var patterns []model.ComplitedAttributePattern
			if err := tx.Find(&patterns, ids).Error; err != nil {
				return Wrap(err, "load complited attribute patterns")
			}
			if len(patterns) != len(ids) {
				return ErrComplitedPatternsNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("ComplitedAttributePatterns").Replace(patterns); err != nil {
				return Wrap(err, "replace complited attribute patterns")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	live := make(map[string]struct{}, 1+len(finalGallery))
	if finalLabel != "" {
		live[finalLabel] = struct{}{}
	}
	for _, u := range finalGallery {
		live[u] = struct{}{}
	}
	if current.Label != "" {
		if _, ok := live[current.Label]; !ok {
			_ = r.deleteFile(ctx, current.Label)
		}
	}
	if galleryUpdate {
		for _, u := range current.Gallery {
			if _, ok := live[u]; !ok {
				_ = r.deleteFile(ctx, u)
			}
		}
	}

	return r.reload(ctx, int(req.GetId()))
}

func (r *cardRepository) Delete(ctx context.Context, req *card.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var current model.Card
	if err := r.db.WithContext(ctx).
		Select("id", "label", "gallery").
		First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", req.GetId())
		}
		return nil, Wrap(err, "load card %d", req.GetId())
	}

	res := r.db.WithContext(ctx).Delete(&model.Card{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete card %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("card %d", req.GetId())
	}

	if err := r.deleteFile(ctx, current.Label); err != nil {
		r.log.Warn("card: delete label file", "card_id", current.Id, "url", current.Label, "error", err)
	}
	for _, u := range current.Gallery {
		if err := r.deleteFile(ctx, u); err != nil {
			r.log.Warn("card: delete gallery file", "card_id", current.Id, "url", u, "error", err)
		}
	}

	return &emptypb.Empty{}, nil
}

func (r *cardRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Category").
		Preload("Category.AttributePattern").
		Preload("Category.AttributePattern.Attributes").
		Preload("SubCategory").
		Preload("Author").
		Preload("Tags").
		Preload("Related").
		Preload("ComplitedAttributePatterns").
		Preload("ComplitedAttributePatterns.AttributePattern").
		Preload("ComplitedAttributePatterns.AttributePattern.Attributes")
}

func (r *cardRepository) reload(ctx context.Context, id int) (*card.Card, error) {
	var m model.Card
	if err := r.preload(r.db.WithContext(ctx)).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", id)
		}
		return nil, Wrap(err, "reload card %d", id)
	}
	return cardToProto(&m), nil
}
