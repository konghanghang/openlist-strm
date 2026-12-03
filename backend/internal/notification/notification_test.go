package notification

import (
	"context"
	"strings"
	"testing"

	"github.com/konghanghang/openlist-strm/internal/config"
)

func TestNotifyErrorDoesNotLeakAPIKey(t *testing.T) {
	const key = "secret-key-123"
	n := NewMediaServerNotifier(&config.MediaServerConfig{
		Enabled: true,
		Type:    "emby",
		Emby:    config.MediaServerInstance{URL: "http://127.0.0.1:1", APIKey: key},
	})

	err := n.NotifyLibraryScan(context.Background(), "/strm")
	if err == nil {
		t.Fatal("expected connection error")
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("error leaks api key: %v", err)
	}
}
