package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"origin-service/internal/origin"
	"origin-service/internal/service"
)

// Handler 原产地判定 HTTP 接口。
type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// Register 注册路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/origin/determine", h.determine)
	mux.HandleFunc("GET /healthz", h.health)
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response failed: %v", err)
	}
}

func (h *Handler) determine(w http.ResponseWriter, r *http.Request) {
	// 拒绝未知字段，避免企业把字段名写错却得到静默忽略
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req origin.ProductRequest
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "请求体解析失败：" + err.Error()})
		return
	}

	resp, err := h.svc.Determine(&req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
