package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/konghanghang/openlist-strm/internal/config"
	"github.com/konghanghang/openlist-strm/internal/storage"
)

func TestGetConfigsIncludesRecentRuns(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := storage.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if err := db.CreateMapping(&storage.Mapping{Name: "movies", Source: "/s", Target: "/t", Extensions: "mkv", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	base := time.Now()
	for i := 0; i < 9; i++ {
		task := &storage.Task{
			TaskID: string(rune('a' + i)), ConfigName: "movies", Status: "completed",
			FilesCreated: i, StartedAt: base.Add(time.Duration(i) * time.Minute),
		}
		if i == 8 {
			task.Errors = "boom"
		}
		if err := db.CreateTask(task); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond) // created_at 排序依赖插入时间
	}

	s := &Server{cfg: &config.Config{}, db: db}
	r := gin.New()
	r.GET("/api/configs", s.handleGetConfigs)
	w := doReq(r, "GET", "/api/configs", nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}

	var body struct {
		Configs []MappingResponse `json:"configs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	runs := body.Configs[0].RecentRuns
	if len(runs) != recentRunsLimit {
		t.Fatalf("runs = %d, want %d", len(runs), recentRunsLimit)
	}
	// 正序：最早的在前，最后一条是最新且带错误
	if runs[0].Changed != 2 || runs[len(runs)-1].Changed != 8 || !runs[len(runs)-1].HasErrors {
		t.Fatalf("runs order/content wrong: first=%+v last=%+v", runs[0], runs[len(runs)-1])
	}
}
