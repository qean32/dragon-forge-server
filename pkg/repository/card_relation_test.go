package repository

import (
	"errors"
	"testing"

	"dragonforge/gen/api/card"
	"dragonforge/pkg/model"
)

func TestAddRelation(t *testing.T) {
	db := newTestDB(t)
	author := model.User{Name: "Tester", Email: "graph@example.invalid"}
	category := model.Category{Name: "Locations"}
	if err := db.Create(&author).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	sub := model.SubCategory{Name: "City", CategoryId: category.Id}
	if err := db.Create(&sub).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.Card{}
	for _, name := range []string{"Capital", "Port", "Gates", "Market"} {
		rows = append(rows, model.Card{Name: name, CategoryId: category.Id, SubCategoryId: sub.Id, AuthorId: author.Id, Attributes: `{"level":7}`, Gallery: []string{"image.png"}})
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewCardRepository(db, nil)
	add := func(from, to int32) (*card.Card, error) {
		return repo.AddRelation(t.Context(), &card.AddRelationRequest{SourceId: from, TargetId: to})
	}
	result, err := add(1, 2)
	if err != nil || len(result.GetRelated()) != 1 || result.Related[0].Id != 2 {
		t.Fatalf("first link: %v %v", result, err)
	}
	for _, tc := range []struct {
		source, target int32
		want           error
	}{
		{0, 2, ErrInvalid}, {1, 1, ErrSelfRelated}, {1, 2, ErrAlreadyExists}, {2, 1, ErrAlreadyExists},
		{99, 1, ErrRelatedNotFound}, {1, 99, ErrRelatedNotFound},
	} {
		if _, err := add(tc.source, tc.target); !errors.Is(err, tc.want) {
			t.Errorf("%v: %v", tc, err)
		}
	}
	errs := make(chan error, 2)
	for _, id := range []int32{3, 4} {
		go func() { _, err := add(1, id); errs <- err }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	saved, err := repo.Get(t.Context(), &card.GetRequest{Id: 1})
	if err != nil || len(saved.GetRelated()) != 3 || saved.Name != "Capital" || saved.Attributes != rows[0].Attributes || len(saved.Gallery) != 1 || saved.Gallery[0] != "image.png" {
		t.Fatalf("saved: %v %v", saved, err)
	}
}
