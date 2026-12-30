package seed

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gorm.io/gorm"

	"dragonforge/gen/api/attribute"
	"dragonforge/gen/api/card"
	"dragonforge/gen/api/dialogue"
	"dragonforge/gen/api/scenario"
	"dragonforge/pkg/repository"
	"dragonforge/pkg/storage"
)

func installDemo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Порт Свободы")
	if created, err := Install(dir); err != nil || !created {
		t.Fatalf("install: %t %v", created, err)
	}
	return dir
}

func openDemo(t *testing.T, dir string) *gorm.DB {
	t.Helper()
	cfg := repository.DBConfigFromEnv()
	cfg.Path = filepath.Join(dir, "dragonforge.db")
	db, err := repository.OpenWithConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := repository.Close(db); err != nil {
			t.Error(err)
		}
	})
	return db
}

// SQLite can allocate different pages to the same indexes. Compare every
// persisted column, including IDs, timestamps, join rows and sequence values.
func snapshot(t *testing.T, db *gorm.DB) map[string][]map[string]any {
	t.Helper()
	var tables []string
	if err := db.Raw("SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name").Scan(&tables).Error; err != nil {
		t.Fatal(err)
	}
	result := make(map[string][]map[string]any)
	for _, table := range tables {
		var rows []map[string]any
		if err := db.Table(table).Order("1, 2").Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		result[table] = rows
	}
	return result
}

func TestIndependentInstallsAndLocalChanges(t *testing.T) {
	a, b := installDemo(t), installDemo(t)
	err := filepath.WalkDir(filepath.Join(a, "scenarios"), func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(a, path)
		if err != nil {
			return err
		}
		x, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		y, err := os.ReadFile(filepath.Join(b, rel))
		if err != nil {
			return err
		}
		if !bytes.Equal(x, y) {
			t.Errorf("different data: %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	db := openDemo(t, a)
	first, second := snapshot(t, db), snapshot(t, openDemo(t, b))
	if len(first) != len(second) || len(first) == 0 {
		t.Fatal("different or missing tables")
	}
	for table, rows := range first {
		if !reflect.DeepEqual(rows, second[table]) {
			t.Errorf("different rows in %s", table)
		}
	}
	if err := db.Exec("UPDATE cards SET name = 'Мой герой' WHERE id = 1").Error; err != nil {
		t.Fatal(err)
	}
	if created, err := Install(a); created || err != nil {
		t.Fatalf("repeat: %v %v", created, err)
	}
	var name string
	if err := db.Raw("SELECT name FROM cards WHERE id=1").Scan(&name).Error; err != nil || name != "Мой герой" {
		t.Fatalf("lost changes: %s %v", name, err)
	}
	if _, err := Install(t.TempDir()); err == nil {
		t.Fatal("accepted unrelated directory")
	}
}

func checkCount(t *testing.T, db *gorm.DB, query string, want int) {
	t.Helper()
	var got int
	if err := db.Raw(query).Scan(&got).Error; err != nil || got != want {
		t.Fatalf("%s: got %d, want %d, error %v", query, got, want, err)
	}
}

func TestStandaloneSQL(t *testing.T) {
	db := openDemo(t, t.TempDir())
	initSQL, err := os.ReadFile("000001_init.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, script := range []string{string(initSQL), catalog, catalog} {
		if err := db.Exec(script).Error; err != nil {
			t.Fatal(err)
		}
	}
	checkCount(t, db, "SELECT count(*) FROM cards", 38)
	checkCount(t, db, "SELECT count(*) FROM card_related", 114)
	checkCount(t, db, "SELECT count(*) FROM pragma_foreign_key_check", 0)
}

func checkStats(t *testing.T, raw string, pattern *attribute.AttributePattern) {
	t.Helper()
	var values map[string]*float64
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		t.Fatal(err)
	}
	if len(values) == 0 || len(values) != len(pattern.GetAttributes()) {
		t.Fatalf("wrong shape: %s %v", raw, pattern)
	}
	for _, a := range pattern.Attributes {
		if v := values[a.Name]; v == nil || *v < 0 {
			t.Errorf("bad %s in %s", a.Name, raw)
		}
	}
}

func TestCatalogViaRepository(t *testing.T) {
	db := openDemo(t, installDemo(t))
	// Same path as the next server startup.
	if err := repository.Migrate(db); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, "SELECT count(*) FROM pragma_foreign_key_check", 0)
	checkCount(t, db, "SELECT count(*) FROM card_related a JOIN card_related b ON a.card_id=b.related_id AND a.related_id=b.card_id", 0)
	checkCount(t, db, "SELECT count(*) FROM card_related", 114)
	checkCount(t, db, "SELECT count(*) FROM card_tags", 116)
	checkCount(t, db, "SELECT count(*) FROM tags WHERE id NOT IN (SELECT tag_id FROM card_tags)", 0)
	checkCount(t, db, "SELECT count(*) FROM sub_categories WHERE id NOT IN (SELECT sub_category_id FROM cards)", 0)
	checkCount(t, db, "WITH RECURSIVE reach(id) AS (SELECT 33 UNION SELECT related_id FROM card_related JOIN reach ON card_id=reach.id) SELECT count(*) FROM reach", 38)
	repo := repository.NewCardRepository(db, nil)
	res, err := repo.GetList(t.Context(), &card.GetListRequest{Take: 100})
	if err != nil || len(res.GetData()) != 38 {
		t.Fatalf("catalog: %v %d", err, len(res.GetData()))
	}
	presets := map[int32]int{}
	for _, c := range res.Data {
		if len(c.Tags) < 2 || len(c.Related) == 0 || c.Author == nil || c.Category == nil || c.SubCategory.GetCategoryId() != c.CategoryId || strings.TrimSpace(c.Description) == "" {
			t.Errorf("incomplete card: %s", c.Name)
		}
		checkStats(t, c.Attributes, c.Category.GetAttributePattern())
		for _, p := range c.ComplitedAttributePatterns {
			presets[p.Id]++
			checkStats(t, p.Attributes, p.AttributePattern)
		}
	}
	if len(presets) != 6 || presets[1] != 2 {
		t.Fatalf("profiles: %v", presets)
	}
}

func TestStoryViaRepositories(t *testing.T) {
	dir := installDemo(t)
	db := openDemo(t, dir)
	store, err := storage.NewMarkdownStore(filepath.Join(dir, "scenarios"), "")
	if err != nil {
		t.Fatal(err)
	}
	stories := repository.NewScenarioRepository(db, store)
	sc, err := stories.Get(t.Context(), &scenario.GetRequest{Id: 1})
	if err != nil || len(sc.GetChapters()) != 3 {
		t.Fatalf("story: %v", err)
	}
	for i, c := range sc.Chapters {
		ref := &scenario.ChapterRef{ChapterId: c.Id, Version: &scenario.Version{Id: sc.Id, Revision: sc.Revision}}
		content, err := stories.GetContent(t.Context(), ref)
		if err != nil || c.Position != int32(i+1) || len(c.Cards) == 0 || !strings.HasPrefix(content.GetMarkdown(), "# "+c.Title+"\n") {
			t.Fatalf("chapter %s: %v", c.Title, err)
		}
	}
	graphs := repository.NewDialogueRepository(db)
	for _, id := range []int32{1, 2} {
		d, err := graphs.Get(t.Context(), &dialogue.GetRequest{Id: id})
		if err != nil {
			t.Fatal(err)
		}
		nodes := map[int32]*dialogue.Node{}
		for _, n := range d.Nodes {
			nodes[n.Id] = n
		}
		visited := map[int32]bool{}
		endings := 0
		var visit func(int32)
		visit = func(id int32) {
			if visited[id] {
				return
			}
			visited[id] = true
			n := nodes[id]
			if n == nil || n.Text == "" {
				t.Fatalf("missing node %d", id)
			}
			terminal := n.Kind == dialogue.NodeKind_NODE_KIND_TERMINAL
			if terminal != (n.Outcome != "") || terminal != (len(n.Choices) == 0) {
				t.Fatalf("bad ending %d", id)
			}
			if terminal {
				endings++
			}
			labels := map[string]bool{}
			for _, e := range n.Choices {
				key := strings.ToLower(strings.TrimSpace(e.Label))
				if key == "" || labels[key] || e.TargetId == id || e.SourceId != id {
					t.Fatalf("invalid choice %v", e)
				}
				labels[key] = true
				visit(e.TargetId)
			}
		}
		visit(d.StartId)
		if len(visited) != len(nodes) || endings != 3 {
			t.Fatalf("dialogue %d: reached %d/%d, endings %d", id, len(visited), len(nodes), endings)
		}
	}
}
