package service

import (
	"encoding/json"
	"errors"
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
