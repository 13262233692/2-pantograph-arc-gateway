package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/crrc/pantograph-arc-gateway/internal/api"
	"github.com/crrc/pantograph-arc-gateway/internal/hal"
	"github.com/crrc/pantograph-arc-gateway/internal/monitor"
	"github.com/crrc/pantograph-arc-gateway/internal/ringbuf"
	"github.com/crrc/pantograph-arc-gateway/pkg/types"
)

type App struct {
	daq     hal.DAQDriver
	ring    *ringbuf.RingBuffer
	monitor *monitor.ArcMonitor
	handler *api.Handler
	server  *http.Server

	cfg types.DAQConfig

	ctx    context.Context
	cancel context.CancelFunc
}

func NewApp() *App {
	cfg := types.DAQConfig{
		DeviceID:   0,
		SampleRate: 1000,
		Channel:    0,
		Gain:       1.0,
	}

	daq := hal.NewSimulatedDAQ()
	ring := ringbuf.NewRingBuffer(8192)
	mon := monitor.NewArcMonitor()
	handler := api.NewHandler(mon)

	ctx, cancel := context.WithCancel(context.Background())

	return &App{
		daq:     daq,
		ring:    ring,
		monitor: mon,
		handler: handler,
		cfg:     cfg,
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (app *App) Init() error {
	log.Println("Initializing pantograph arc monitoring system...")

	err := app.daq.Init(app.cfg)
	if err != nil {
		log.Printf("DAQ init error: %v", err)
		return err
	}
	log.Println("DAQ driver initialized")

	app.monitor.Start()
	app.handler.SetRunning(true)
	log.Println("Monitor started")

	return nil
}

func (app *App) Start() error {
	err := app.daq.Start()
	if err != nil {
		log.Printf("DAQ start error: %v", err)
		return err
	}
	log.Println("DAQ acquisition started")

	go app.acquisitionLoop()
	go app.processingLoop()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("X-Service", "pantograph-arc-gateway")
		c.Header("X-Version", "v1.0.0")
		c.Next()
	})

	apiGroup := r.Group("/api")
	app.handler.RegisterRoutes(apiGroup)

	app.server = &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("HTTP server starting on :8080")
		if err := app.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	return nil
}

func (app *App) acquisitionLoop() {
	log.Println("Acquisition loop started")
	for {
		select {
		case <-app.ctx.Done():
			log.Println("Acquisition loop stopped")
			return
		default:
			frame, err := app.daq.ReadFrame(10 * time.Millisecond)
			if err != nil {
				if err == hal.ErrTimeout {
					continue
				}
				log.Printf("DAQ read error: %v", err)
				time.Sleep(1 * time.Millisecond)
				continue
			}

			err = app.ring.Write(frame)
			if err != nil {
				if err == ringbuf.ErrFull {
					continue
				}
				log.Printf("Ring buffer write error: %v", err)
			}
		}
	}
}

func (app *App) processingLoop() {
	log.Println("Processing loop started")
	batch := make([]types.RawFrame, 64)

	for {
		select {
		case <-app.ctx.Done():
			log.Println("Processing loop stopped")
			return
		default:
			n, err := app.ring.ReadMany(batch)
			if err != nil {
				if err == ringbuf.ErrEmpty {
					time.Sleep(500 * time.Microsecond)
					continue
				}
				log.Printf("Ring buffer read error: %v", err)
				time.Sleep(1 * time.Millisecond)
				continue
			}

			for i := 0; i < n; i++ {
				app.monitor.ProcessFrame(&batch[i])
			}
		}
	}
}

func (app *App) Stop() {
	log.Println("Shutting down pantograph arc monitoring system...")

	app.cancel()

	ctxShutDown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if app.server != nil {
		if err := app.server.Shutdown(ctxShutDown); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
		log.Println("HTTP server stopped")
	}

	if err := app.daq.Stop(); err != nil {
		log.Printf("DAQ stop error: %v", err)
	}
	log.Println("DAQ stopped")

	if err := app.daq.Close(); err != nil {
		log.Printf("DAQ close error: %v", err)
	}
	log.Println("DAQ closed")

	app.monitor.Stop()
	log.Println("Monitor stopped")

	log.Println("System shutdown complete")
}

func (app *App) WaitForSignal() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigCh
	log.Printf("Received signal: %v", sig)
}

func main() {
	app := NewApp()

	if err := app.Init(); err != nil {
		log.Fatalf("Initialization failed: %v", err)
	}

	if err := app.Start(); err != nil {
		log.Fatalf("Start failed: %v", err)
	}

	log.Println("Pantograph arc monitoring system is running")
	log.Println("API endpoint: http://localhost:8080/api/v1/status")
	log.Println("Stats endpoint: http://localhost:8080/api/v1/stats")
	log.Println("Health check: http://localhost:8080/api/v1/health")

	app.WaitForSignal()
	app.Stop()
}
