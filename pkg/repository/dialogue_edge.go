package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	pb "dragonforge/gen/api/dialogue"
	"dragonforge/pkg/model"
)

func edgeByID(d *pb.Dialogue, id int32) *pb.Edge {
	for _, n := range d.Nodes {
		for _, e := range n.Choices {
			if e.Id == id {
				return e
			}
		}
	}
	return nil
}

func (r *dialogueRepository) GetEdge(ctx context.Context, req *pb.Item) (*pb.Edge, error) {
	d, err := r.Get(ctx, &pb.GetRequest{Id: req.GetDialogueId()})
	if err != nil {
		return nil, err
	}
	edge := edgeByID(d, req.Id)
	if edge == nil {
		return nil, ErrNotFound
	}
	return edge, nil
}

// Все пути записи используют один набор проверок. ID уже существующих вариантов сохраняются.
func saveChoices(tx *gorm.DB, d *pb.Dialogue, source *pb.Node, choices []*pb.Edge) error {
	if source == nil {
		return ErrNotFound
	}
	if source.Kind == pb.NodeKind_NODE_KIND_TERMINAL && len(choices) > 0 {
		return Invalidf("terminal node cannot have choices")
	}
	kept := make(map[int32]bool)
	labels := make(map[string]bool)
	for order, e := range choices {
		label := strings.TrimSpace(e.GetLabel())
		if label == "" || e.TargetId == source.Id || e.TargetId <= 0 || e.SourceId != 0 && e.SourceId != source.Id {
			return Invalidf("choice")
		}
		if nodeByID(d, e.TargetId) == nil {
			return ErrNotFound
		}
		key := strings.ToLower(label)
		if labels[key] {
			return AlreadyExistsf("choice label")
		}
		labels[key] = true
		row := model.DialogueEdge{DialogueId: d.Id, SourceId: source.Id, TargetId: e.TargetId, Label: label, Ordinal: order}
		if e.Id == 0 {
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			continue
		}
		old := edgeByID(d, e.Id)
		if old == nil || old.SourceId != source.Id {
			return ErrNotFound
		}
		if kept[e.Id] {
			return Invalidf("duplicate edge id")
		}
		kept[e.Id] = true
		if err := tx.Model(&model.DialogueEdge{}).Where("id = ? AND dialogue_id = ?", e.Id, d.Id).Select("TargetId", "Label", "Ordinal").Updates(row).Error; err != nil {
			return err
		}
	}
	for _, old := range source.Choices {
		if !kept[old.Id] {
			if err := tx.Delete(&model.DialogueEdge{}, old.Id).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *dialogueRepository) CreateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		e := req.GetEdge()
		if e == nil || e.Id != 0 {
			return ErrInvalid
		}
		source := nodeByID(d, e.SourceId)
		return saveChoices(tx, d, source, append(source.GetChoices(), e))
	})
}

func (r *dialogueRepository) UpdateEdge(ctx context.Context, req *pb.EdgeRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		e := req.GetEdge()
		if e.GetId() <= 0 {
			return ErrInvalid
		}
		source := nodeByID(d, e.SourceId)
		updated := make([]*pb.Edge, 0, len(source.GetChoices()))
		found := false
		for _, item := range source.GetChoices() {
			if item.Id == e.Id {
				item = e
				found = true
			}
			updated = append(updated, item)
		}
		if !found {
			return ErrNotFound
		}
		return saveChoices(tx, d, source, updated)
	})
}

func (r *dialogueRepository) DeleteEdge(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		if edgeByID(d, req.Id) == nil {
			return ErrNotFound
		}
		return tx.Delete(&model.DialogueEdge{}, req.Id).Error
	})
}
