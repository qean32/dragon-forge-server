package repository

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	pb "dragonforge/gen/api/scenario"
	"dragonforge/pkg/model"
)

func chapterRow(tx *gorm.DB, ref *pb.ChapterRef) (model.Chapter, error) {
	var ch model.Chapter
	if ref.GetChapterId() <= 0 || ref.GetVersion().GetId() <= 0 {
		return ch, ErrInvalid
	}
	err := tx.Where("scenario_id = ? AND id = ?", ref.Version.Id, ref.ChapterId).First(&ch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ch, ErrNotFound
	}
	return ch, err
}

func (r *scenarioRepository) GetChapter(ctx context.Context, ref *pb.ChapterRef) (*pb.Chapter, error) {
	v := ref.GetVersion()
	d, err := r.Get(ctx, &pb.GetRequest{Id: v.GetId()})
	if err != nil {
		return nil, err
	}
	if d.Revision != v.Revision {
		return nil, ErrScenarioConflict
	}
	for _, ch := range d.Chapters {
		if ch.Id == ref.ChapterId {
			return ch, nil
		}
	}
	return nil, ErrNotFound
}

func (r *scenarioRepository) CreateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error) {
	title := strings.TrimSpace(req.GetTitle())
	if title == "" || req.GetChapterId() != 0 {
		return nil, ErrInvalid
	}
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, files *chapterChange) error {
		var count int64
		if err := tx.Model(&model.Chapter{}).Where("scenario_id = ?", req.Version.Id).Count(&count).Error; err != nil {
			return err
		}
		ch := model.Chapter{ScenarioId: req.Version.Id, Title: title, Position: int32(count) + 1}
		if err := tx.Create(&ch).Error; err != nil {
			return err
		}
		key, err := r.files.Write(ch.ScenarioId, int32(ch.Id), "")
		if err != nil {
			return err
		}
		files.created = key
		return tx.Model(&ch).Update("file_key", key).Error
	})
}

func (r *scenarioRepository) UpdateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error) {
	title := strings.TrimSpace(req.GetTitle())
	if title == "" {
		return nil, Requiredf("title")
	}
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, _ *chapterChange) error {
		ch, err := chapterRow(tx, &pb.ChapterRef{Version: req.Version, ChapterId: req.ChapterId})
		if err != nil {
			return err
		}
		return tx.Model(&ch).Update("title", title).Error
	})
}

func (r *scenarioRepository) DeleteChapter(ctx context.Context, ref *pb.ChapterRef) (*pb.Scenario, error) {
	return r.change(ctx, ref.GetVersion(), func(tx *gorm.DB, files *chapterChange) error {
		ch, err := chapterRow(tx, ref)
		if err != nil {
			return err
		}
		if err = tx.Delete(&ch).Error; err != nil {
			return err
		}
		files.obsolete = ch.FileKey
		return tx.Model(&model.Chapter{}).Where("scenario_id = ? AND position > ?", ch.ScenarioId, ch.Position).
			Update("position", gorm.Expr("position - 1")).Error
	})
}

func (r *scenarioRepository) ReorderChapters(ctx context.Context, req *pb.OrderRequest) (*pb.Scenario, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, _ *chapterChange) error {
		var chapters []model.Chapter
		if err := tx.Where("scenario_id = ?", req.Version.Id).Find(&chapters).Error; err != nil {
			return err
		}
		if len(req.ChapterIds) != len(chapters) {
			return Invalidf("chapter count")
		}
		positions := make(map[int32]int32, len(chapters))
		for _, ch := range chapters {
			positions[int32(ch.Id)] = ch.Position
		}
		for i, id := range req.ChapterIds {
			old, ok := positions[id]
			if !ok {
				return Invalidf("chapter order")
			}
			delete(positions, id)
			if next := int32(i + 1); next != old {
				if err := tx.Model(&model.Chapter{}).Where("id = ?", id).Update("position", next).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *scenarioRepository) AttachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error) {
	return r.change(ctx, req.GetChapter().GetVersion(), func(tx *gorm.DB, _ *chapterChange) error {
		ch, err := chapterRow(tx, req.Chapter)
		if err != nil {
			return err
		}
		if req.CardId <= 0 {
			return ErrInvalid
		}
		var count int64
		if err = tx.Model(&model.Card{}).Where("id = ?", req.CardId).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return NotFoundf("card")
		}
		insert := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.ChapterCard{ChapterId: int32(ch.Id), CardId: req.CardId})
		if insert.Error != nil {
			return insert.Error
		}
		if insert.RowsAffected == 0 {
			return ErrAlreadyExists
		}
		return nil
	})
}

func (r *scenarioRepository) DetachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error) {
	return r.change(ctx, req.GetChapter().GetVersion(), func(tx *gorm.DB, _ *chapterChange) error {
		ch, err := chapterRow(tx, req.Chapter)
		if err != nil {
			return err
		}
		if req.CardId <= 0 {
			return ErrInvalid
		}
		q := tx.Where("chapter_id = ? AND card_id = ?", ch.Id, req.CardId).Delete(&model.ChapterCard{})
		if q.Error != nil {
			return q.Error
		}
		if q.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	})
}
