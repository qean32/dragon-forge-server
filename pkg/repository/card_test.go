package repository

import (
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"dragonforge/gen/api/card"
	"dragonforge/pkg/model"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg := defaultDBConfig()
	cfg.Path = filepath.Join(t.TempDir(), "repository.db")
	db, err := OpenWithConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := Close(db); err != nil {
			t.Error(err)
		}
	})
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCardPageMatchesAllTags(t *testing.T) {
	db := newTestDB(t)
	tags := []model.Tag{{Name: "metal"}, {Name: "weapon"}}
	if err := db.Create(&tags).Error; err != nil {
		t.Fatal(err)
	}
	category := model.Category{Name: "Gear"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	sub := model.SubCategory{Name: "Weapons", CategoryId: category.Id}
	if err := db.Create(&sub).Error; err != nil {
		t.Fatal(err)
	}
	author := model.User{Name: "Tester", Email: "test@example.invalid"}
	if err := db.Create(&author).Error; err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"Shield", "Sword", "Axe"} {
		m := model.Card{Name: name, Tags: tags, CategoryId: category.Id, SubCategoryId: sub.Id, AuthorId: author.Id}
		if i == 0 {
			m.Tags = tags[:1]
		}
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}
	repo := NewCardRepository(db, nil)
	req := &card.GetListRequest{TagIds: []int32{int32(tags[0].Id), int32(tags[1].Id), int32(tags[0].Id)}, Take: 1}
	for index, name := range []string{"Axe", "Sword"} {
		req.Skip = int32(index)
		page, err := repo.GetList(t.Context(), req)
		if err != nil || page.GetTotal() != 2 || len(page.GetData()) != 1 || page.Data[0].Name != name {
			t.Fatalf("page %d: %v %v", index, page, err)
		}
	}
}
