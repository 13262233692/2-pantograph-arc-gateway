package api

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/crrc/pantograph-arc-gateway/internal/monitor"
	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

type Handler struct {
	monitor *monitor.ArcMonitor
	mu      sync.RWMutex
	running bool
}

func NewHandler(m *monitor.ArcMonitor) *Handler {
	return &Handler{
		monitor: m,
		running: false,
	}
}

func (h *Handler) SetRunning(running bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.running = running
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/v1")
	{
		v1.GET("/status", h.GetStatus)
		v1.GET("/stats", h.GetStats)
		v1.POST("/control/start", h.StartMonitor)
		v1.POST("/control/stop", h.StopMonitor)
		v1.POST("/control/reset", h.ResetStats)
		v1.GET("/health", h.HealthCheck)
	}
}

type StatusResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    types.ArcStatus `json:"data"`
}

type StatsResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    types.MonitorStats `json:"data"`
}

type HealthResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Status    string `json:"status"`
		Running   bool   `json:"running"`
		Timestamp string `json:"timestamp"`
	} `json:"data"`
}

type ControlResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Success bool   `json:"success"`
		Action  string `json:"action"`
	} `json:"data"`
}

func (h *Handler) GetStatus(c *gin.Context) {
	status := h.monitor.GetLastStatus()

	c.JSON(http.StatusOK, StatusResponse{
		Code:    0,
		Message: "success",
		Data:    status,
	})
}

func (h *Handler) GetStats(c *gin.Context) {
	stats := h.monitor.GetStats()

	c.JSON(http.StatusOK, StatsResponse{
		Code:    0,
		Message: "success",
		Data:    stats,
	})
}

func (h *Handler) StartMonitor(c *gin.Context) {
	h.monitor.Start()
	h.SetRunning(true)

	resp := ControlResponse{
		Code:    0,
		Message: "monitor started",
	}
	resp.Data.Success = true
	resp.Data.Action = "start"

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) StopMonitor(c *gin.Context) {
	h.monitor.Stop()
	h.SetRunning(false)

	resp := ControlResponse{
		Code:    0,
		Message: "monitor stopped",
	}
	resp.Data.Success = true
	resp.Data.Action = "stop"

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ResetStats(c *gin.Context) {
	h.monitor.Reset()

	resp := ControlResponse{
		Code:    0,
		Message: "stats reset",
	}
	resp.Data.Success = true
	resp.Data.Action = "reset"

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) HealthCheck(c *gin.Context) {
	resp := HealthResponse{
		Code:    0,
		Message: "ok",
	}
	resp.Data.Status = "healthy"
	resp.Data.Running = h.monitor.IsRunning()
	resp.Data.Timestamp = h.monitor.GetStats().LastUpdate.String()

	c.JSON(http.StatusOK, resp)
}
