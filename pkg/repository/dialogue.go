package repository

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	pb "dragonforge/gen/api/dialogue"
	"dragonforge/pkg/model"
)

type DialogueRepository interface {
	Create(ctx context.Context, req *pb.Details) (*pb.Dialogue, error)
	Get(ctx context.Context, req *pb.GetRequest) (*pb.Dialogue, error)
	GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error)
	Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Dialogue, error)
	Delete(ctx context.Context, req *pb.Version) (*emptypb.Empty, error)
	CreateNode(ctx context.Context, req *pb.CreateNodeRequest) (*pb.Dialogue, error)
	GetNode(ctx context.Context, req *pb.Item) (*pb.Node, error)
	UpdateNode(ctx context.Context, req *pb.UpdateNodeRequest) (*pb.Dialogue, error)
	MoveNode(ctx context.Context, req *pb.MoveNodeRequest) (*pb.Dialogue, error)
	DeleteNode(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error)
	CreateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error)
	GetEdge(ctx context.Context, req *pb.Item) (*pb.Edge, error)
	UpdateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error)
	DeleteEdge(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error)
}

type dialogueRepository struct{ db *gorm.DB }

func NewDialogueRepository(db *gorm.DB) DialogueRepository {
	return &dialogueRepository{db}
}

var ErrDialogueConflict = errors.New("dialogue revision changed")

func summary(d model.Dialogue) *pb.Dialogue {
	return &pb.Dialogue{Id: int32(d.Id), Revision: d.Revision, StartId: d.StartId, Details: &pb.Details{
		Title: d.Title, Description: d.Description, Context: d.Context}}
}

func readDialogue(tx *gorm.DB, id int32) (*pb.Dialogue, error) {
	var d model.Dialogue
	if err := tx.First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var rows []model.DialogueNode
	if err := tx.Where("dialogue_id = ?", id).Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	var edges []model.DialogueEdge
	if err := tx.Where("dialogue_id = ?", id).Order("ordinal, id").Find(&edges).Error; err != nil {
		return nil, err
	}
	out := summary(d)
	byID := make(map[int32]*pb.Node, len(rows))
	for _, r := range rows {
		n := &pb.Node{Id: int32(r.Id), Text: r.Text, Speaker: pb.Speaker(r.Speaker), Kind: pb.NodeKind(r.Kind), Outcome: r.Outcome, X: r.X, Y: r.Y}
		out.Nodes = append(out.Nodes, n)
		byID[n.Id] = n
	}
	for _, e := range edges {
		if n := byID[e.SourceId]; n != nil {
			n.Choices = append(n.Choices, &pb.Edge{Id: int32(e.Id), SourceId: e.SourceId, TargetId: e.TargetId, Label: e.Label})
		}
	}
	return out, nil
}

func (r *dialogueRepository) Get(ctx context.Context, req *pb.GetRequest) (*pb.Dialogue, error) {
	if req.GetId() <= 0 {
		return nil, ErrInvalid
	}
	var out *pb.Dialogue
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result, err := readDialogue(tx, req.Id)
		out = result
		return err
	})
	return out, err
}

func (r *dialogueRepository) GetList(ctx context.Context, req *pb.GetListRequest) (*pb.GetListResponse, error) {
	skip, take := pageBounds(req.GetSkip(), req.GetTake())
	q := r.db.WithContext(ctx).Model(&model.Dialogue{})
	if search := strings.TrimSpace(req.GetSearch()); search != "" {
		q = q.Where("title LIKE ?", "%"+search+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []model.Dialogue
	if err := q.Order("updated_at DESC, id DESC").Offset(skip).Limit(take).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := &pb.GetListResponse{Total: int32(total)}
	for _, d := range rows {
		out.Data = append(out.Data, summary(d))
	}
	return out, nil
}

func details(in *pb.Details) (model.Dialogue, error) {
	d := model.Dialogue{Title: strings.TrimSpace(in.GetTitle()), Description: strings.TrimSpace(in.GetDescription()), Context: strings.TrimSpace(in.GetContext())}
	if d.Title == "" {
		return d, Requiredf("title")
	}
	return d, nil
}

func (r *dialogueRepository) Create(ctx context.Context, req *pb.Details) (*pb.Dialogue, error) {
	d, err := details(req)
	if err != nil {
		return nil, err
	}
	d.Revision = 1
	if err := r.db.WithContext(ctx).Create(&d).Error; err != nil {
		return nil, err
	}
	return summary(d), nil
}

// Сначала резервируем версию в БД. Любая ошибка откатывает и версию, и все правки.
func reserve(tx *gorm.DB, v *pb.Version) error {
	if v.GetId() <= 0 || v.GetRevision() <= 0 {
		return ErrInvalid
	}
	q := tx.Model(&model.Dialogue{}).Where("id = ? AND revision = ?", v.Id, v.Revision).Update("revision", gorm.Expr("revision + 1"))
	if q.Error != nil {
		return q.Error
	}
	if q.RowsAffected == 1 {
		return nil
	}
	var count int64
	if err := tx.Model(&model.Dialogue{}).Where("id = ?", v.Id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return ErrDialogueConflict
}

func (r *dialogueRepository) change(ctx context.Context, v *pb.Version, apply func(*gorm.DB, *pb.Dialogue) error) (*pb.Dialogue, error) {
	var out *pb.Dialogue
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := reserve(tx, v); err != nil {
			return err
		}
		d, err := readDialogue(tx, v.Id)
		if err != nil {
			return err
		}
		if err = apply(tx, d); err != nil {
			return err
		}
		out, err = readDialogue(tx, v.Id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *dialogueRepository) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.Dialogue, error) {
	data, err := details(req.GetDetails())
	if err != nil {
		return nil, err
	}
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		return tx.Model(&model.Dialogue{}).Where("id = ?", d.Id).Select("Title", "Description", "Context").Updates(data).Error
	})
}

func (r *dialogueRepository) Delete(ctx context.Context, v *pb.Version) (*emptypb.Empty, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := reserve(tx, v); err != nil {
			return err
		}
		if err := tx.Where("dialogue_id = ?", v.Id).Delete(&model.DialogueEdge{}).Error; err != nil {
			return err
		}
		if err := tx.Where("dialogue_id = ?", v.Id).Delete(&model.DialogueNode{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Dialogue{}, v.Id).Error
	})
	return &emptypb.Empty{}, err
}
