package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	pb "dragonforge/gen/api/scenario"
	"dragonforge/pkg/model"
	"dragonforge/pkg/storage"
)

func (r *scenarioRepository) GetContent(ctx context.Context, ref *pb.ChapterRef) (*pb.Content, error) {
	v := ref.GetVersion()
	if v.GetId() <= 0 || v.GetRevision() <= 0 || ref.GetChapterId() <= 0 {
		return nil, ErrInvalid
	}
	var row struct {
		Revision int32
		FileKey  string
	}
	err := r.db.WithContext(ctx).Table("chapters AS c").Select("c.file_key, s.revision").
		Joins("JOIN scenarios AS s ON s.id = c.scenario_id").Where("s.id = ? AND c.id = ?", v.Id, ref.ChapterId).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.Revision != v.Revision {
		return nil, ErrScenarioConflict
	}
	text, err := r.files.Read(row.FileKey)
	if errors.Is(err, storage.ErrMarkdownMissing) {
		// Версия могла смениться между запросом к БД и открытием файла.
		var count int64
		if e := r.db.WithContext(ctx).Model(&model.Scenario{}).Where("id = ? AND revision = ?", v.Id, v.Revision).Count(&count).Error; e != nil {
			return nil, e
		}
		if count == 0 {
			return nil, ErrScenarioConflict
		}
	}
	if err != nil {
		return nil, err
	}
	return &pb.Content{Markdown: text}, nil
}

func (r *scenarioRepository) SaveContent(ctx context.Context, req *pb.SaveContentRequest) (*pb.Scenario, error) {
	return r.change(ctx, req.GetChapter().GetVersion(), func(tx *gorm.DB, files *chapterChange) error {
		ch, err := chapterRow(tx, req.Chapter)
		if err != nil {
			return err
		}
		key, err := r.files.Write(ch.ScenarioId, int32(ch.Id), req.Markdown)
		if err != nil {
			return err
		}
		files.created = key
		files.obsolete = ch.FileKey
		return tx.Model(&ch).Update("file_key", key).Error
	})
}
