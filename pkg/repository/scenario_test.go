package repository

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pb "dragonforge/gen/api/scenario"
	"dragonforge/pkg/model"
	"dragonforge/pkg/storage"
)

func TestScenarioFilesAndChapters(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files, err := storage.NewMarkdownStore(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	r := NewScenarioRepository(db, files)
	ctx := t.Context()
	var sc *pb.Scenario
	ok := func(result *pb.Scenario, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if sc != nil && result.Revision != sc.Revision+1 {
			t.Fatal("revision", result)
		}
		sc = result
	}
	v := func() *pb.Version { return &pb.Version{Id: sc.Id, Revision: sc.Revision} }
	chapter := func(id int32) *pb.ChapterRef { return &pb.ChapterRef{Version: v(), ChapterId: id} }
	ok(r.Create(ctx, &pb.Details{Title: "Story"}))
	ok(r.Update(ctx, &pb.UpdateRequest{Version: v(), Details: &pb.Details{Title: "Voyage"}}))
	ok(r.CreateChapter(ctx, &pb.ChapterRequest{Version: v(), Title: "../first"}))
	id := sc.Chapters[0].Id
	old := chapter(id)
	text := "# Глава 🌌\r\n\r\n- **Ключ**  \n\n| a | b |\n|---|---|\n| 1 | 2 |\n"
	ok(r.SaveContent(ctx, &pb.SaveContentRequest{Chapter: chapter(id), Markdown: text}))
	if _, err = r.SaveContent(ctx, &pb.SaveContentRequest{Chapter: old, Markdown: "conflict"}); !errors.Is(err, ErrScenarioConflict) {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		data, err := r.GetContent(ctx, chapter(id))
		if err != nil || data.Markdown != text {
			t.Fatal(err, data)
		}
		paths, _ := filepath.Glob(filepath.Join(dir, "*", "*.md"))
		if len(paths) != 1 {
			t.Fatal(paths)
		}
		b, err := os.ReadFile(paths[0])
		if err != nil || string(b) != text {
			t.Fatal(err, string(b))
		}
	}
	check()
	if _, err = r.SaveContent(ctx, &pb.SaveContentRequest{Chapter: chapter(id), Markdown: strings.Repeat("x", storage.MaxMarkdownBytes+1)}); !errors.Is(err, storage.ErrMarkdownInvalid) {
		t.Fatal(err)
	}
	// Файл уже создан, но SQLite отказывает при переключении указателя.
	if err = db.Exec("CREATE TRIGGER reject_update BEFORE UPDATE OF file_key ON chapters BEGIN SELECT RAISE(ABORT, 'fixture'); END").Error; err != nil {
		t.Fatal(err)
	}
	if _, err = r.SaveContent(ctx, &pb.SaveContentRequest{Chapter: chapter(id), Markdown: "rollback"}); err == nil {
		t.Fatal("expected write failure")
	}
	if err = db.Exec("DROP TRIGGER reject_update").Error; err != nil {
		t.Fatal(err)
	}
	check()
	ok(r.UpdateChapter(ctx, &pb.ChapterRequest{Version: v(), ChapterId: id, Title: "First"}))
	ok(r.CreateChapter(ctx, &pb.ChapterRequest{Version: v(), Title: "Second"}))
	second := sc.Chapters[1].Id
	if _, err = r.ReorderChapters(ctx, &pb.OrderRequest{Version: v(), ChapterIds: []int32{second, second}}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	ok(r.ReorderChapters(ctx, &pb.OrderRequest{Version: v(), ChapterIds: []int32{second, id}}))
	if sc.Chapters[0].Id != second || sc.Chapters[1].Position != 2 {
		t.Fatal(sc)
	}
	list, err := r.GetList(ctx, &pb.GetListRequest{Search: "Voy"})
	if err != nil || list.Total != 1 || list.Data[0].ChapterCount != 2 || list.Data[0].Id != sc.Id {
		t.Fatal(err, list)
	}
	other, err := r.Create(ctx, &pb.Details{Title: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.DeleteChapter(ctx, &pb.ChapterRef{Version: &pb.Version{Id: other.Id, Revision: 1}, ChapterId: id}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	for _, err := range []error{
		db.Create(&model.User{Name: "Example", Email: "reader@example.invalid"}).Error,
		db.Create(&model.Category{Name: "Town"}).Error,
		db.Create(&model.SubCategory{Name: "Street", CategoryId: 1}).Error,
		db.Create(&model.Card{Name: "Shop", AuthorId: 1, CategoryId: 1, SubCategoryId: 1}).Error,
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	link := func(card int32) *pb.CardRequest { return &pb.CardRequest{Chapter: chapter(id), CardId: card} }
	if _, err = r.AttachCard(ctx, link(99)); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	ok(r.AttachCard(ctx, link(1)))
	if _, err = r.AttachCard(ctx, link(1)); !errors.Is(err, ErrAlreadyExists) {
		t.Fatal(err)
	}
	ch, err := r.GetChapter(ctx, chapter(id))
	if err != nil || len(ch.Cards) != 1 || ch.Cards[0].Name != "Shop" {
		t.Fatal(ch, err)
	}
	ok(r.DetachCard(ctx, link(1)))
	ok(r.AttachCard(ctx, link(1)))
	ok(r.DeleteChapter(ctx, chapter(second)))
	check()
	var row model.Chapter
	if err = db.First(&row, id).Error; err != nil {
		t.Fatal(err)
	}
	if err = files.Remove(row.FileKey); err != nil {
		t.Fatal(err)
	}
	if _, err = r.GetContent(ctx, chapter(id)); !errors.Is(err, storage.ErrMarkdownMissing) {
		t.Fatal(err)
	}
	ok(r.SaveContent(ctx, &pb.SaveContentRequest{Chapter: chapter(id), Markdown: text}))
	if _, err = r.Delete(ctx, v()); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err = db.Model(&model.ChapterCard{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal(err, count)
	}
	if err = db.Model(&model.Card{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatal(err, count)
	}
	if paths, _ := filepath.Glob(filepath.Join(dir, "*", "*.md")); len(paths) > 0 {
		t.Fatal(paths)
	}
}

func TestConcurrentScenarioEdits(t *testing.T) {
	files, err := storage.NewMarkdownStore(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	repo := NewScenarioRepository(newTestDB(t), files)
	sc, err := repo.Create(ctx, &pb.Details{Title: "Story"})
	if err != nil {
		t.Fatal(err)
	}
	sc, err = repo.CreateChapter(ctx, &pb.ChapterRequest{Version: &pb.Version{Id: sc.Id, Revision: 1}, Title: "Act"})
	if err != nil {
		t.Fatal(err)
	}
	ref := &pb.ChapterRef{Version: &pb.Version{Id: sc.Id, Revision: 2}, ChapterId: sc.Chapters[0].Id}
	results := make(chan error, 2)
	for _, text := range []string{"a", "b"} {
		go func() {
			_, e := repo.SaveContent(ctx, &pb.SaveContentRequest{Chapter: ref, Markdown: text})
			results <- e
		}()
	}
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, ErrScenarioConflict) || b == nil && errors.Is(a, ErrScenarioConflict)) {
		t.Fatal(a, b)
	}
}
