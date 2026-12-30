package repository

import (
	"errors"
	"testing"

	"dragonforge/gen/api/complited"
	"dragonforge/pkg/model"
)

func TestCompiledPatternLifecycle(t *testing.T) {
	db := newTestDB(t)
	template := model.AttributePattern{Name: "Sword", Attributes: []model.Attribute{{Name: "damage", FormulaName: "damage"}}}
	if err := db.Create(&template).Error; err != nil {
		t.Fatal(err)
	}

	repo := NewComplitedRepository(db)
	ctx := t.Context()
	input := &complited.CreateRequest{AttributePatternId: int32(template.Id), Attributes: "{"}
	if _, err := repo.Create(ctx, input); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid JSON: %v", err)
	}
	input.Attributes = `{"damage":12}`
	created, err := repo.Create(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if created.Attributes != input.Attributes || len(created.GetAttributePattern().GetAttributes()) != 1 {
		t.Fatalf("invalid pattern %v", created)
	}
	page, err := repo.GetList(ctx, &complited.GetListRequest{AttributePatternId: &input.AttributePatternId, Take: 1000})
	if err != nil || page.GetTotal() != 1 || len(page.GetData()) != 1 || page.Data[0].Id != created.Id {
		t.Fatalf("list: %v %v", page, err)
	}
	updatedJSON := `{"damage":0}`
	updated, err := repo.Update(ctx, &complited.UpdateRequest{Id: created.Id, Attributes: &updatedJSON})
	if err != nil || updated.GetAttributes() != updatedJSON || updated.GetAttributePatternId() != input.AttributePatternId {
		t.Fatalf("update: %v %v", updated, err)
	}
	if _, err := repo.Delete(ctx, &complited.DeleteRequest{Id: created.Id}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, &complited.GetRequest{Id: created.Id}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
}
