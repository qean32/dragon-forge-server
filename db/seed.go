// Package seed installs the DragonField demo into a new, isolated directory.
package seed

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	"dragonforge/pkg/model"
	"dragonforge/pkg/repository"
	"dragonforge/pkg/storage"
)

//go:embed 000002_seed.up.sql
var catalog string

//go:embed story.sql
var story string

//go:embed chapters/*.md
var chapters embed.FS

const marker = "dragonfield-port-v1"

// Install publishes SQLite and Markdown together. A second run leaves local edits intact.
func Install(dir string) (bool, error) {
	if strings.TrimSpace(dir) == "" {
		return false, errors.New("укажите каталог демобазы")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return false, err
	}
	if _, err := os.Lstat(dir); err == nil {
		stamp, err := os.ReadFile(filepath.Join(dir, ".seed"))
		if err != nil || string(stamp) != marker {
			return false, fmt.Errorf("каталог %s уже занят, выберите новый через -dir", dir)
		}
		for _, name := range []string{"dragonforge.db", "scenarios"} {
			info, err := os.Stat(filepath.Join(dir, name))
			if err != nil || (name == "scenarios" && !info.IsDir()) || (name == "dragonforge.db" && (!info.Mode().IsRegular() || info.Size() == 0)) {
				return false, fmt.Errorf("неполная демобаза в %s, проверьте %s", dir, name)
			}
		}
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return false, err
	}
	stage, err := os.MkdirTemp(parent, ".dragonfield-seed-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(stage)
	if err := build(stage); err != nil {
		return false, err
	}
	if err := os.WriteFile(filepath.Join(stage, ".seed"), []byte(marker), 0600); err != nil {
		return false, err
	}
	if err := os.Rename(stage, dir); err != nil {
		return false, err
	}
	return true, nil
}

func build(dir string) (err error) {
	cfg := repository.DBConfigFromEnv()
	cfg.Path = filepath.Join(dir, "dragonforge.db")
	db, err := repository.OpenWithConfig(cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, repository.Close(db)) }()
	if err = repository.Migrate(db); err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(catalog).Error; err != nil {
			return fmt.Errorf("каталог: %w", err)
		}
		if err := tx.Exec(story).Error; err != nil {
			return fmt.Errorf("сюжет: %w", err)
		}
		return writeChapters(tx, filepath.Join(dir, "scenarios"))
	})
}

func writeChapters(db *gorm.DB, dir string) error {
	var rows []model.Chapter
	if err := db.Order("id").Find(&rows).Error; err != nil {
		return err
	}
	store, err := storage.NewMarkdownStore(dir, "")
	if err != nil {
		return err
	}
	for _, ch := range rows {
		raw, err := chapters.ReadFile(fmt.Sprintf("chapters/%d.md", ch.Id))
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		// The key comes from the embedded fixture, never from an existing database.
		if !filepath.IsLocal(ch.FileKey) {
			return fmt.Errorf("некорректный ключ главы %d", ch.Id)
		}
		path := filepath.Join(dir, ch.FileKey)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(path, []byte(text), 0600); err != nil {
			return err
		}
		if _, err = store.Read(ch.FileKey); err != nil {
			return fmt.Errorf("чтение главы %d: %w", ch.Id, err)
		}
	}
	return nil
}
