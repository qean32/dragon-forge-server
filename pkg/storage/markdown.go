package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"unicode/utf8"

	"github.com/google/uuid"
)

const MaxMarkdownBytes = 2 << 20

var (
	ErrMarkdownMissing = errors.New("chapter file missing")
	ErrMarkdownRead    = errors.New("cannot read chapter file")
	ErrMarkdownWrite   = errors.New("cannot write chapter file")
	ErrMarkdownInvalid = errors.New("invalid or oversized markdown")
	chapterPath        = regexp.MustCompile(`^scenario-[1-9][0-9]*/chapter-[1-9][0-9]*-[0-9a-f-]{36}\.md$`)
)

type MarkdownStore struct{ dir string }

// Файлы глав не должны попадать в открытый HTTP-каталог загрузок.
func NewMarkdownStore(dir, uploads string) (*MarkdownStore, error) {
	if dir == "" {
		return nil, errors.New("empty scenario directory")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(abs, 0700); err != nil {
		return nil, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	if uploads != "" {
		public, err := filepath.Abs(uploads)
		if err != nil {
			return nil, err
		}
		if real, e := filepath.EvalSymlinks(public); e == nil {
			public = real
		}
		if rel, e := filepath.Rel(public, abs); e == nil && filepath.IsLocal(rel) {
			return nil, errors.New("scenario directory must be outside uploads")
		}
	}
	return &MarkdownStore{dir: abs}, nil
}

// Публикуется новый файл. Старый остаётся доступен до фиксации транзакции.
func (s *MarkdownStore) Write(scenarioID, chapterID int32, text string) (string, error) {
	if scenarioID <= 0 || chapterID <= 0 || len(text) > MaxMarkdownBytes || !utf8.ValidString(text) {
		return "", ErrMarkdownInvalid
	}
	key := fmt.Sprintf("scenario-%d/chapter-%d-%s.md", scenarioID, chapterID, uuid.NewString())
	if err := s.writeFile(key, text); err != nil {
		return "", fmt.Errorf("%w: %w", ErrMarkdownWrite, err)
	}
	return key, nil
}

func (s *MarkdownStore) writeFile(key, text string) error {
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err = root.MkdirAll(filepath.Dir(key), 0700); err != nil {
		return err
	}
	tmp := key + ".tmp"
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	if _, err = f.WriteString(text); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, key)
}

func (s *MarkdownStore) Read(key string) (string, error) {
	if !chapterPath.MatchString(key) {
		return "", ErrMarkdownRead
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrMarkdownRead, err)
	}
	defer root.Close()
	f, err := root.Open(key)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrMarkdownMissing
	}
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrMarkdownRead, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxMarkdownBytes+1))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrMarkdownRead, err)
	}
	if len(data) > MaxMarkdownBytes || !utf8.Valid(data) {
		return "", ErrMarkdownRead
	}
	return string(data), nil
}

func (s *MarkdownStore) Remove(key string) error {
	if !chapterPath.MatchString(key) {
		return ErrMarkdownInvalid
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err = root.Remove(key); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
