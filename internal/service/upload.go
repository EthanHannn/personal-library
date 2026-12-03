package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/EthanHannn/personal-library/internal/gateway"
	"github.com/EthanHannn/personal-library/internal/management"
)

func (a manageAPI) upload(w http.ResponseWriter, r *http.Request) {
	if !a.available(w) {
		return
	}
	// Keep normal API deadlines short; a 512 MiB authenticated transfer can take
	// roughly 24 minutes on the current 3 Mbps link. Limits/one upload slot remain.
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(30 * time.Minute))
	_ = controller.SetWriteDeadline(time.Now().Add(31 * time.Minute))
	parts, err := r.MultipartReader()
	if err != nil {
		gateway.Error(w, 400, "invalid_upload", "上传表单无效")
		return
	}
	j, err := a.jobs.Upload(r.Context(), parts)
	if errors.Is(err, management.ErrUploadBusy) {
		w.Header().Set("Retry-After", "5")
		gateway.Error(w, 429, "upload_busy", err.Error())
		return
	}
	if err != nil {
		manageError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	jsonResponse(w, j)
}

func (a manageAPI) importCover(w http.ResponseWriter, r *http.Request) {
	if !a.available(w) {
		return
	}
	j, err := a.jobs.Job(r.Context(), r.PathValue("id"))
	var p management.Preview
	if err != nil || (j.Kind != "import" && j.Kind != "collect") || (j.Status != "review" && j.Status != "completed") || json.Unmarshal(j.Result, &p) != nil || p.Cover == nil {
		gateway.Error(w, 404, "not_found", "暂无待导入封面")
		return
	}
	f, err := a.jobs.Covers.Open(p.Cover.Path)
	if err != nil {
		gateway.Error(w, 404, "not_found", "封面文件不可用")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeContent(w, r, "cover.jpg", time.Time{}, f)
}

func (a manageAPI) uploadCover(w http.ResponseWriter, r *http.Request) {
	if !a.available(w) {
		return
	}
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(2 * time.Minute))
	_ = controller.SetWriteDeadline(time.Now().Add(2*time.Minute + 30*time.Second))
	id, err := integer(r.PathValue("id"), 0, 1, 1<<53-1)
	if err != nil {
		gateway.Error(w, 400, "invalid_book", "作品编号无效")
		return
	}
	parts, err := r.MultipartReader()
	if err != nil {
		gateway.Error(w, 400, "invalid_upload", "上传表单无效")
		return
	}
	var cover []byte
	seen := false
	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			gateway.Error(w, 400, "invalid_upload", "封面上传中断，请重试")
			return
		}
		if part.FormName() != "cover" || seen {
			gateway.Error(w, 400, "invalid_upload", "仅接受单个 cover 图片字段")
			return
		}
		seen = true
		data, readErr := io.ReadAll(io.LimitReader(part, management.MaxUploadCover+1))
		_ = part.Close()
		if readErr != nil || int64(len(data)) > management.MaxUploadCover || len(data) == 0 {
			gateway.Error(w, 400, "invalid_upload", "封面必须为 1 字节至 6 MiB 的图片")
			return
		}
		cover = data
	}
	if !seen {
		gateway.Error(w, 400, "invalid_upload", "请选择封面图片")
		return
	}
	updatedAt, err := a.jobs.SetCover(r.Context(), id, cover)
	if err != nil {
		manageError(w, err)
		return
	}
	jsonResponse(w, map[string]any{
		"bookId":   id,
		"coverUrl": fmt.Sprintf("/api/v1/books/%d/cover?v=%d", id, updatedAt),
	})
}
