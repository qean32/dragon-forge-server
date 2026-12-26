package repository

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	attribute "dragonforge/gen/api/attribute"
	"dragonforge/pkg/model"
)

func (r *attributeRepository) CreatePattern(ctx context.Context, req *attribute.CreatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	attrIDs := dedupInt32(req.GetAttributeIds())

	var created *model.AttributePattern
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m := &model.AttributePattern{Name: req.GetName()}
		if err := tx.Create(m).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return AlreadyExistsf("attribute pattern %q", req.GetName())
			}
			return Wrap(err, "create attribute pattern")
		}

		if len(attrIDs) > 0 {
			var attrs []model.Attribute
			if err := tx.Find(&attrs, attrIDs).Error; err != nil {
				return Wrap(err, "load attributes")
			}
			if len(attrs) != len(attrIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.AttributePattern{IdType: model.IdType{Id: m.Id}}).
				Association("Attributes").Replace(attrs); err != nil {
				return Wrap(err, "replace attributes")
			}
		}
		created = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetPattern(ctx, &attribute.GetPatternRequest{Id: int32(created.Id)})
}

func (r *attributeRepository) GetPattern(ctx context.Context, req *attribute.GetPatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var m model.AttributePattern
	if err := r.db.WithContext(ctx).
		Preload("Attributes").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("attribute pattern %d", req.GetId())
		}
		return nil, Wrap(err, "get attribute pattern %d", req.GetId())
	}
	return attributePatternToProto(&m), nil
}

func (r *attributeRepository) GetPatternList(ctx context.Context, req *attribute.GetPatternListRequest) (*attribute.GetPatternListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	skip, take := pageBounds(req.GetSkip(), req.GetTake())

	base := func(q *gorm.DB) *gorm.DB {
		if search := strings.TrimSpace(req.GetSearch()); search != "" {
			like := "%" + strings.ToLower(search) + "%"
			q = q.Where("LOWER(COALESCE(name, '')) LIKE ?", like)
		}
		return q
	}

	var total int64
	if err := base(r.db.WithContext(ctx).Model(&model.AttributePattern{})).Count(&total).Error; err != nil {
		return nil, Wrap(err, "count attribute patterns")
	}

	var rows []model.AttributePattern
	if err := base(r.db.WithContext(ctx).Model(&model.AttributePattern{})).
		Preload("Attributes").
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list attribute patterns")
	}

	out := make([]*attribute.AttributePattern, 0, len(rows))
	for i := range rows {
		out = append(out, attributePatternToProto(&rows[i]))
	}
	return &attribute.GetPatternListResponse{Data: out, Total: int32(total)}, nil
}

func (r *attributeRepository) UpdatePattern(ctx context.Context, req *attribute.UpdatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	attrIDs := dedupInt32(req.GetAttributeIds())

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{}
		if req.Name != nil {
			updates["name"] = req.GetName()
		}
		if len(updates) > 0 {
			if err := tx.Model(&model.AttributePattern{}).
				Where("id = ?", req.GetId()).
				Updates(updates).Error; err != nil {
				return Wrap(err, "update attribute pattern %d", req.GetId())
			}
		}

		if len(attrIDs) > 0 {
			var attrs []model.Attribute
			if err := tx.Find(&attrs, attrIDs).Error; err != nil {
				return Wrap(err, "load attributes")
			}
			if len(attrs) != len(attrIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.AttributePattern{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Attributes").Replace(attrs); err != nil {
				return Wrap(err, "replace attributes")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetPattern(ctx, &attribute.GetPatternRequest{Id: req.GetId()})
}

func (r *attributeRepository) DeletePattern(ctx context.Context, req *attribute.DeletePatternRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).Delete(&model.AttributePattern{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete attribute pattern %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("attribute pattern %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func attributePatternToProto(m *model.AttributePattern) *attribute.AttributePattern {
	if m == nil {
		return nil
	}
	out := &attribute.AttributePattern{
		Id:   int32(m.Id),
		Name: m.Name,
	}
	for i := range m.Attributes {
		out.Attributes = append(out.Attributes, attributeToProto(&m.Attributes[i]))
	}
	return out
}
