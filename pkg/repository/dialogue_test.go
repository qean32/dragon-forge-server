package repository

import (
	"errors"
	"math"
	"testing"

	pb "dragonforge/gen/api/dialogue"
	"dragonforge/pkg/model"
)

func TestDialogue(t *testing.T) {
	db := newTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	r := NewDialogueRepository(db)
	ctx := t.Context()
	var d *pb.Dialogue
	accept := func(result *pb.Dialogue, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if d != nil && result.Revision != d.Revision+1 {
			t.Fatal("wrong version", result)
		}
		d = result
	}
	accept(r.Create(ctx, &pb.Details{Title: " Inn ", Description: "a", Context: "b"}))
	version := func() *pb.Version { return &pb.Version{Id: d.Id, Revision: d.Revision} }
	old := version()
	accept(r.Update(ctx, &pb.UpdateRequest{Version: version(), Details: &pb.Details{Title: "Gate"}}))
	if d.Details.Context != "" {
		t.Fatal(d)
	}
	if _, err := r.Delete(ctx, old); !errors.Is(err, ErrDialogueConflict) {
		t.Fatal(err)
	}
	line := func(text string) *pb.Node {
		return &pb.Node{Kind: pb.NodeKind_NODE_KIND_LINE, Speaker: pb.Speaker_SPEAKER_NPC, Text: text}
	}
	accept(r.CreateNode(ctx, &pb.CreateNodeRequest{Version: version(), Node: line("Halt")}))
	first := d.StartId
	if first == 0 {
		t.Fatal(d)
	}
	accept(r.CreateNode(ctx, &pb.CreateNodeRequest{Version: version(), ParentId: first, Label: "Ask", Node: line("Name?")}))
	second := d.Nodes[1].Id
	end := &pb.Node{Kind: pb.NodeKind_NODE_KIND_TERMINAL, Text: "Welcome", Outcome: "gate_open"}
	accept(r.CreateNode(ctx, &pb.CreateNodeRequest{Version: version(), Node: end, ParentId: second, Label: "Pass"}))
	last := d.Nodes[2].Id
	if d.Nodes[2].Outcome != "gate_open" {
		t.Fatal(d)
	}
	edge := func(a, b int32, label string) *pb.EdgeRequest {
		return &pb.EdgeRequest{Version: version(), Edge: &pb.Edge{SourceId: a, TargetId: b, Label: label}}
	}
	for _, tc := range []*pb.EdgeRequest{edge(first, first, "self"), edge(first, second, " ASK "), edge(last, second, "no"), edge(first, 999, "missing")} {
		if _, err := r.CreateEdge(ctx, tc); err == nil {
			t.Fatal(tc)
		}
	}
	if _, err := r.CreateNode(ctx, &pb.CreateNodeRequest{Version: version(), ParentId: last, Label: "Bad", Node: line("rollback")}); err == nil {
		t.Fatal("terminal allowed")
	}
	accept(r.CreateEdge(ctx, edge(first, last, "Enter")))
	if len(d.Nodes) != 3 || len(d.Nodes[0].Choices) != 2 {
		t.Fatal(d)
	}
	e := d.Nodes[0].Choices[1]
	e.Label = "Accept"
	accept(r.UpdateEdge(ctx, &pb.EdgeRequest{Version: version(), Edge: e}))
	item := func(id int32) *pb.Item { return &pb.Item{DialogueId: d.Id, Id: id} }
	stored, err := r.GetEdge(ctx, item(e.Id))
	if err != nil || stored.Label != "Accept" {
		t.Fatal(stored, err)
	}
	accept(r.DeleteEdge(ctx, &pb.DeleteItemRequest{Version: version(), Id: e.Id}))
	accept(r.CreateEdge(ctx, edge(second, first, "Return")))
	n := d.Nodes[1]
	n.Text = "Changed"
	n.Choices = append(n.Choices, &pb.Edge{Label: "oops", TargetId: 999})
	if _, err := r.UpdateNode(ctx, &pb.UpdateNodeRequest{Version: version(), Node: n}); err == nil {
		t.Fatal("bad choice")
	}
	saved, err := r.GetNode(ctx, item(second))
	if err != nil || saved.Text != "Name?" || len(saved.Choices) != 2 {
		t.Fatal(saved, err)
	}
	if _, err := r.MoveNode(ctx, &pb.MoveNodeRequest{Version: version(), Id: first, X: math.NaN()}); err == nil {
		t.Fatal("NaN")
	}
	accept(r.MoveNode(ctx, &pb.MoveNodeRequest{Version: version(), Id: first, X: -42, Y: 130}))
	if d.Nodes[0].X != -42 {
		t.Fatal(d)
	}
	end.Id = second
	accept(r.UpdateNode(ctx, &pb.UpdateNodeRequest{Version: version(), Node: end, Start: true}))
	if d.StartId != second || len(d.Nodes[1].Choices) != 0 {
		t.Fatal(d)
	}
	accept(r.DeleteNode(ctx, &pb.DeleteItemRequest{Version: version(), Id: second}))
	if d.StartId != first || len(d.Nodes[0].Choices) > 0 {
		t.Fatal(d)
	}
	other, err := r.Create(ctx, &pb.Details{Title: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	other, err = r.CreateNode(ctx, &pb.CreateNodeRequest{Version: &pb.Version{Id: other.Id, Revision: 1}, Node: line("Elsewhere")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.CreateEdge(ctx, edge(first, other.StartId, "outside")); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	list, err := r.GetList(ctx, &pb.GetListRequest{Search: "Gat"})
	if err != nil || list.Total != 1 || len(list.Data) != 1 || len(list.Data[0].Nodes) != 0 {
		t.Fatal(list, err)
	}
	accept(r.CreateEdge(ctx, edge(first, last, "Finish")))
	if _, err := r.Delete(ctx, version()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, &pb.GetRequest{Id: d.Id}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&model.DialogueEdge{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if err := db.Model(&model.DialogueNode{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatal(count, err)
	}
}

func TestDialogueRevisionAndInvalidNodes(t *testing.T) {
	r := NewDialogueRepository(newTestDB(t))
	ctx := t.Context()
	if _, err := r.Create(ctx, &pb.Details{Title: " "}); !errors.Is(err, ErrRequired) {
		t.Fatal(err)
	}
	d, err := r.Create(ctx, &pb.Details{Title: "Initial"})
	if err != nil {
		t.Fatal(err)
	}
	v := &pb.Version{Id: d.Id, Revision: d.Revision}
	for _, node := range []*pb.Node{
		nil,
		{Kind: pb.NodeKind_NODE_KIND_TERMINAL, Text: "No outcome"},
		{Kind: pb.NodeKind_NODE_KIND_LINE, Text: "Not a terminal", Outcome: "invalid"},
		{Kind: pb.NodeKind_NODE_KIND_LINE, Speaker: 42, Text: "Unknown speaker"},
		{Kind: pb.NodeKind_NODE_KIND_LINE, Text: "   "},
		{Kind: pb.NodeKind_NODE_KIND_LINE, Text: "Invalid choice", Choices: []*pb.Edge{nil}},
	} {
		if _, err := r.CreateNode(ctx, &pb.CreateNodeRequest{Version: v, Node: node}); !errors.Is(err, ErrInvalid) {
			t.Errorf("node %v: got %v", node, err)
		}
	}
	results := make(chan error, 2)
	for _, title := range []string{"A", "B"} {
		go func() {
			_, err := r.Update(ctx, &pb.UpdateRequest{Version: v, Details: &pb.Details{Title: title}})
			results <- err
		}()
	}
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, ErrDialogueConflict) || b == nil && errors.Is(a, ErrDialogueConflict)) {
		t.Fatalf("expected one winner and one conflict, got %v, %v", a, b)
	}
	got, err := r.Get(ctx, &pb.GetRequest{Id: d.Id})
	if err != nil || got.Revision != 2 || len(got.Nodes) != 0 {
		t.Fatal(got, err)
	}
}
