package repository

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"dragonforge/gen/api/card"
	"dragonforge/pkg/model"
)

const maxRelatedDepth = 1

func cardToProto(m *model.Card) *card.Card {
	return cardToProtoDepth(m, 0)
}

func cardToProtoDepth(m *model.Card, depth int) *card.Card {
	if m == nil {
		return nil
	}

	out := &card.Card{
		Id:            int32(m.Id),
		CategoryId:    int32(m.CategoryId),
		SubCategoryId: int32(m.SubCategoryId),
		AuthorId:      int32(m.AuthorId),
		Name:          m.Name,
		Subtitle:      m.SubTitle,
		Description:   m.Description,
		Label:         m.Label,
		Gallery:       m.Gallery,
		Attributes:    m.Attributes,
	}
	if !m.CreatedAt.IsZero() {
		out.CreatedAt = timestamppb.New(m.CreatedAt)
	}
	if !m.UpdatedAt.IsZero() {
		out.UpdatedAt = timestamppb.New(m.UpdatedAt)
	}
	if m.Category != nil {
		out.Category = categoryToProto(m.Category)
	}
	if m.SubCategory != nil {
		out.SubCategory = subCategoryToProto(m.SubCategory)
	}
	if m.Author != nil {
		out.Author = userToPublicProto(m.Author)
	}
	for i := range m.Tags {
		out.Tags = append(out.Tags, tagToProto(&m.Tags[i]))
	}

	for i := range m.ComplitedAttributePatterns {
		out.ComplitedAttributePatterns = append(
			out.ComplitedAttributePatterns,
			complitedToProto(&m.ComplitedAttributePatterns[i]),
		)
	}

	if depth < maxRelatedDepth {
		for i := range m.Related {
			out.Related = append(out.Related, cardToProtoDepth(&m.Related[i], depth+1))
		}
	} else {
		for i := range m.Related {
			out.Related = append(out.Related, &card.Card{Id: int32(m.Related[i].Id)})
		}
	}
	return out
}
