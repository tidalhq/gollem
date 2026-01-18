package gemini

import (
	"context"
	"testing"
)

func TestNewWithAPIKeyRequiresKey(t *testing.T) {
	client, err := NewWithAPIKey(context.Background(), "")
	if err == nil {
		t.Fatalf("expected error for empty api key, got client=%v", client)
	}
}
