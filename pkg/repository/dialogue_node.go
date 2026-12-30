package repository

import (
	"context"
	"math"
	"strings"

	"gorm.io/gorm"

	pb "dragonforge/gen/api/dialogue"
	"dragonforge/pkg/model"
)

func nodeByID(d *pb.Dialogue, id int32) *pb.Node {
	for _, n := range d.Nodes {
		if n.Id == id {
			return n
		}
	}
	return nil
}

func (r *dialogueRepository) GetNode(ctx context.Context, req *pb.Item) (*pb.Node, error) {
	d, err := r.Get(ctx, &pb.GetRequest{Id: req.GetDialogueId()})
	if err != nil {
		return nil, err
	}
	n := nodeByID(d, req.Id)
	if n == nil {
		return nil, ErrNotFound
	}
	return n, nil
}

func validPosition(x, y float64) bool {
	return math.Abs(x) <= 1e6 && math.Abs(y) <= 1e6
}

func nodeRow(id int32, n *pb.Node) (model.DialogueNode, error) {
	row := model.DialogueNode{DialogueId: id, Text: strings.TrimSpace(n.GetText()), Speaker: int32(n.GetSpeaker()), Kind: int32(n.GetKind()), Outcome: strings.TrimSpace(n.GetOutcome()), X: n.GetX(), Y: n.GetY()}
	if row.Text == "" || !validPosition(row.X, row.Y) {
		return row, Invalidf("node text or position")
	}
	if _, ok := pb.Speaker_name[row.Speaker]; !ok {
		return row, Invalidf("speaker")
	}
	switch n.Kind {
	case pb.NodeKind_NODE_KIND_LINE:
		if row.Outcome != "" {
			return row, Invalidf("outcome on line")
		}
	case pb.NodeKind_NODE_KIND_TERMINAL:
		if row.Outcome == "" || len(n.Choices) > 0 {
			return row, Invalidf("terminal outcome or choices")
		}
	default:
		return row, Invalidf("node kind")
	}
	return row, nil
}

func setStart(tx *gorm.DB, id, start int32) error {
	return tx.Model(&model.Dialogue{}).Where("id = ?", id).Update("start_id", start).Error
}

func (r *dialogueRepository) CreateNode(ctx context.Context, req *pb.CreateNodeRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		n := req.GetNode()
		if n.GetId() != 0 || req.ParentId < 0 || req.ParentId == 0 && req.Label != "" {
			return ErrInvalid
		}
		row, err := nodeRow(d.Id, n)
		if err != nil {
			return err
		}
		if err = tx.Create(&row).Error; err != nil {
			return err
		}
		source := &pb.Node{Id: int32(row.Id), Kind: n.Kind}
		if err = saveChoices(tx, d, source, n.Choices); err != nil {
			return err
		}
		if req.ParentId != 0 {
			parent := nodeByID(d, req.ParentId)
			d.Nodes = append(d.Nodes, source)
			edge := &pb.Edge{TargetId: source.Id, Label: req.Label}
			if err = saveChoices(tx, d, parent, append(parent.GetChoices(), edge)); err != nil {
				return err
			}
		}
		if req.Start || d.StartId == 0 {
			return setStart(tx, d.Id, source.Id)
		}
		return nil
	})
}

func (r *dialogueRepository) UpdateNode(ctx context.Context, req *pb.UpdateNodeRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		n := req.GetNode()
		source := nodeByID(d, n.GetId())
		if source == nil {
			return ErrNotFound
		}
		row, err := nodeRow(d.Id, n)
		if err != nil {
			return err
		}
		if err = tx.Model(&model.DialogueNode{}).Where("id = ?", n.Id).Select("Text", "Speaker", "Kind", "Outcome", "X", "Y").Updates(row).Error; err != nil {
			return err
		}
		source.Kind = n.Kind
		if err = saveChoices(tx, d, source, n.Choices); err != nil {
			return err
		}
		if req.Start {
			return setStart(tx, d.Id, n.Id)
		}
		return nil
	})
}

func (r *dialogueRepository) MoveNode(ctx context.Context, req *pb.MoveNodeRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		if nodeByID(d, req.Id) == nil {
			return ErrNotFound
		}
		if !validPosition(req.X, req.Y) {
			return Invalidf("position")
		}
		return tx.Model(&model.DialogueNode{}).Where("id = ?", req.Id).Select("X", "Y").Updates(model.DialogueNode{X: req.X, Y: req.Y}).Error
	})
}

func (r *dialogueRepository) DeleteNode(ctx context.Context, req *pb.DeleteItemRequest) (*pb.Dialogue, error) {
	return r.change(ctx, req.GetVersion(), func(tx *gorm.DB, d *pb.Dialogue) error {
		if nodeByID(d, req.Id) == nil {
			return ErrNotFound
		}
		if err := tx.Where("dialogue_id = ? AND (source_id = ? OR target_id = ?)", d.Id, req.Id, req.Id).Delete(&model.DialogueEdge{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&model.DialogueNode{}, req.Id).Error; err != nil {
			return err
		}
		if d.StartId != req.Id {
			return nil
		}
		var next int32
		for _, n := range d.Nodes {
			if n.Id != req.Id {
				next = n.Id
				break
			}
		}
		return setStart(tx, d.Id, next)
	})
}
