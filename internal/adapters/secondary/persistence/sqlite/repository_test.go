package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := ensureSchema(db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	return db
}

func TestSessionStore_SaveGet(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	repo := NewSessionStore(db)
	ctx := context.Background()

	saved := domain.SessionState{
		SessionID:      "s1",
		ConversationID: "c1",
		Workflow:       "onboarding",
		State:          "welcome",
		Data:           map[string]any{"a": "b"},
		UpdatedAt:      time.Now().UTC(),
	}
	if err := repo.Save(ctx, saved); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := repo.Get(ctx, "c1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Workflow != "onboarding" {
		t.Fatalf("unexpected workflow: %s", got.Workflow)
	}
}

func TestMessageLogRepository_UpdateStatus(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	repo := NewMessageLogRepository(db)
	ctx := context.Background()
	rec := domain.MessageRecord{
		ID:             "1",
		Direction:      "outbound",
		Platform:       "whatsapp",
		AccountID:      "a1",
		ConversationID: "c1",
		MessageID:      "m1",
		Text:           "hello",
		Status:         "queued",
		OccurredAt:     time.Now().UTC(),
	}
	if err := repo.SaveOutbound(ctx, rec); err != nil {
		t.Fatalf("save outbound: %v", err)
	}
	if err := repo.UpdateDeliveryStatus(ctx, "m1", "sent"); err != nil {
		t.Fatalf("update status: %v", err)
	}
}
