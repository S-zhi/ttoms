package engine

import (
	"context"
	"testing"
	"time"

	types "btoms/kitex_gen/ttoms/types"

	_ "github.com/go-sql-driver/mysql"
)

func TestEngineCreateAndRun(t *testing.T) {
	store, err := NewStore("root:btoms123@tcp(127.0.0.1:3306)/btoms?charset=utf8mb4&parseTime=true&loc=Local")
	if err != nil {
		t.Skipf("MySQL not available, skipping integration test: %v", err)
	}
	defer store.Close()

	model := NewMockChatModel([]Tool{
		&AnalyzePromptTool{},
		&CheckSlotsTool{},
		&FillSlotsTool{},
		&GenerateTitleTool{},
		&GenerateCodeTool{},
		&ValidateCodeTool{},
	})
	eng := NewEngine(model, store)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := eng.CreateAndRun(ctx, "展示快速排序算法流程", &types.ProjectSlots{
		AlgorithmType: stringPtr("quicksort"),
	}, "test_user")
	if err != nil {
		t.Fatalf("CreateAndRun failed: %v", err)
	}

	if resp.ProjectId == "" {
		t.Error("expected non-empty project_id")
	}
	if resp.Title == "" {
		t.Error("expected non-empty title")
	}
	if resp.Status != types.ProjectStatus_PENDING {
		t.Errorf("expected PENDING status, got %d", resp.Status)
	}

	pipeCh := eng.EventBus().Subscribe(resp.ProjectId)
	stepCh := eng.EventBus().SubscribeSteps(resp.ProjectId)

	stageCount := 0
	stepCount := 0

	deadline := time.After(10 * time.Second)
loop:
	for {
		select {
		case <-deadline:
			t.Error("timeout waiting for pipeline events")
			break loop
		case ev, ok := <-pipeCh:
			if !ok {
				break loop
			}
			stageCount++
			t.Logf("[STAGE] %s: %s (%v)", ev.Stage, ev.Message, ev.Status)
			if ev.Stage == "done" {
				break loop
			}
		case ev, ok := <-stepCh:
			if !ok {
				break loop
			}
			stepCount++
			t.Logf("[STEP] %s | %s: %s", ev.Phase, ev.AgentName, ev.Content)
		}
	}

	if stageCount == 0 {
		t.Error("expected at least one pipeline event")
	}
	t.Logf("Total: %d stages, %d REACT steps", stageCount, stepCount)
}
