package repository

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	pb "dragonforge/gen/api/scenario"
	"dragonforge/pkg/model"
)

type ScenarioRepository interface {
	Create(ctx context.Context, req *pb.Details) (*pb.Scenario, error)
	Get(ctx context.Context, req *pb.GetRequest) (*pb.Scenario, error)
	GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error)
	Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Scenario, error)
	Delete(ctx context.Context, req *pb.Version) (*emptypb.Empty, error)
	CreateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error)
	GetChapter(ctx context.Context, req *pb.ChapterRef) (*pb.Chapter, error)
	UpdateChapter(ctx context.Context, req *pb.ChapterRequest) (*pb.Scenario, error)
	DeleteChapter(ctx context.Context, req *pb.ChapterRef) (*pb.Scenario, error)
	ReorderChapters(ctx context.Context, req *pb.OrderRequest) (*pb.Scenario, error)
	AttachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error)
	DetachCard(ctx context.Context, req *pb.CardRequest) (*pb.Scenario, error)
	GetContent(ctx context.Context, req *pb.ChapterRef) (*pb.Content, error)
	SaveContent(ctx context.Context, req *pb.SaveContentRequest) (*pb.Scenario, error)
}

type ChapterFiles interface {
	Write(scenarioID, chapterID int32, text string) (string, error)
	Read(key string) (string, error)
	Remove(key string) error
}

type scenarioRepository struct {
	db    *gorm.DB
	files ChapterFiles
}

func NewScenarioRepository(db *gorm.DB, files ChapterFiles) ScenarioRepository {
	return &scenarioRepository{db, files}
}

var ErrScenarioConflict = errors.New("scenario revision changed")

func scenarioSummary(row model.Scenario) *pb.Scenario {
	return &pb.Scenario{Id: int32(row.Id), Revision: row.Revision, Details: &pb.Details{Title: row.Title, Description: row.Description}}
}

func readScenario(tx *gorm.DB, id int32) (*pb.Scenario, error) {
	if id <= 0 {
		return nil, ErrInvalid
	}
	var row model.Scenario
	if err := tx.First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := scenarioSummary(row)
	var chapters []model.Chapter
	if err := tx.Where("scenario_id = ?", id).Order("position, id").Find(&chapters).Error; err != nil {
		return nil, err
	}
	out.ChapterCount = int32(len(chapters))
	byID := make(map[int32]*pb.Chapter, len(chapters))
	for _, ch := range chapters {
		c := &pb.Chapter{Id: int32(ch.Id), Title: ch.Title, Position: ch.Position}
		byID[c.Id] = c
		out.Chapters = append(out.Chapters, c)
	}
	var links []struct {
		ChapterID             int32
		ID                    int32
		Name, Subtitle, Label string
	}
	err := tx.Table("chapter_cards AS link").
		Select("link.chapter_id, c.id, c.name, c.subtitle, c.label").
		Joins("JOIN cards AS c ON c.id = link.card_id").
		Joins("JOIN chapters AS ch ON ch.id = link.chapter_id").
		Where("ch.scenario_id = ?", id).Order("c.name, c.id").Scan(&links).Error
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		c := byID[link.ChapterID]
		c.Cards = append(c.Cards, &pb.CardLink{Id: link.ID, Name: link.Name, Subtitle: link.Subtitle, Label: link.Label})
	}
	return out, nil
}

func (r *scenarioRepository) Get(ctx context.Context, req *pb.GetRequest) (*pb.Scenario, error) {
	var result *pb.Scenario
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = readScenario(tx, req.GetId())
		return err
	})
	return result, err
}

func (r *scenarioRepository) GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error) {
	skip, take := pageBounds(req.GetSkip(), req.GetTake())
	q := r.db.WithContext(ctx).Model(&model.Scenario{})
	if search := strings.TrimSpace(req.GetSearch()); search != "" {
		q = q.Where("title LIKE ?", "%"+search+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		model.Scenario
		ChapterCount int32
	}
	err := q.Select("scenarios.*, (SELECT count(*) FROM chapters WHERE scenario_id = scenarios.id) AS chapter_count").
		Order("updated_at DESC, id DESC").Offset(skip).Limit(take).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := &pb.GetListResponse{Total: int32(total)}
	for _, row := range rows {
		item := scenarioSummary(row.Scenario)
		item.ChapterCount = row.ChapterCount
		result.Data = append(result.Data, item)
	}
	return result, nil
}

func (r *scenarioRepository) Create(ctx context.Context, req *pb.Details) (*pb.Scenario, error) {
	row := model.Scenario{Title: strings.TrimSpace(req.GetTitle()), Description: strings.TrimSpace(req.GetDescription()), Revision: 1}
	if row.Title == "" {
		return nil, Requiredf("title")
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, err
	}
	return scenarioSummary(row), nil
}

func reserveScenario(tx *gorm.DB, v *pb.Version) error {
	if v.GetId() <= 0 || v.GetRevision() <= 0 {
		return ErrInvalid
	}
	q := tx.Model(&model.Scenario{}).Where("id = ? AND revision = ?", v.Id, v.Revision).Update("revision", gorm.Expr("revision + 1"))
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected == 1 {
		return nil
	}
	var count int64
	if err := tx.Model(&model.Scenario{}).Where("id = ?", v.Id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return ErrScenarioConflict
}

func (r *scenarioRepository) cleanup(keys ...string) {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := r.files.Remove(key); err != nil {
			slog.Warn("remove unused chapter file", "key", key, "err", err)
		}
	}
}

// Новый файл удаляется при откате. Старый можно удалить только после успешного COMMIT.
type chapterChange struct {
	created  string
	obsolete string
}

func (r *scenarioRepository) change(ctx context.Context, v *pb.Version, apply func(*gorm.DB, *chapterChange) error) (*pb.Scenario, error) {
	var files chapterChange
	var out *pb.Scenario
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := reserveScenario(tx, v); err != nil {
			return err
		}
		if err := apply(tx, &files); err != nil {
			return err
		}
		var err error
		out, err = readScenario(tx, v.Id)
		return err
	})
	if err != nil {
		r.cleanup(files.created)
		return nil, err
	}
	r.cleanup(files.obsolete)
	return out, nil
}

func (r *scenarioRepository) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Scenario, error) {
	details := req.GetDetails()
	title := strings.TrimSpace(details.GetTitle())
	if title == "" {
		return nil, Requiredf("title")
	}
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, _ *chapterChange) error {
		return tx.Model(&model.Scenario{}).Where("id = ?", req.Version.Id).Select("Title", "Description").
			Updates(model.Scenario{Title: title, Description: strings.TrimSpace(details.Description)}).Error
	})
}

func (r *scenarioRepository) Delete(ctx context.Context, v *pb.Version) (*emptypb.Empty, error) {
	var keys []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := reserveScenario(tx, v); err != nil {
			return err
		}
		if err := tx.Model(&model.Chapter{}).Where("scenario_id = ?", v.Id).Pluck("file_key", &keys).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Scenario{}, v.Id).Error
	})
	if err != nil {
		return nil, err
	}
	r.cleanup(keys...)
	return &emptypb.Empty{}, nil
}
