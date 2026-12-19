// จุดเริ่มต้นของ backend: โหลด config -> ต่อ DB/Redis -> สร้างตาราง -> ผูก route -> เปิด server
//
// คอมเมนต์ที่ขึ้นต้นด้วย @ ด้านล่างเป็นข้อมูลสำหรับ Swagger (swag อ่านไปสร้างไฟล์ใน docs/)
//
//	@title			Mini Parcel & Status Tracker API
//	@version		1.0
//	@description	API for creating parcels, listing them and updating their status.
//	@BasePath		/
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	// import แบบ _ เพื่อให้ไฟล์ใน docs/ ลงทะเบียนเอกสาร Swagger ตอนโปรแกรมเริ่ม
	_ "github.com/sukritta5447/mini-parcel-status-tracker/backend/docs"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/config"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/handler"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/repository"
	"github.com/sukritta5447/mini-parcel-status-tracker/backend/internal/service"
)

func main() {
	// แยก logic ไปไว้ใน run() เพื่อให้คืน error ได้ตามปกติ
	// main() มีหน้าที่แค่ log แล้วออกด้วย exit code 1 เมื่อมีปัญหา
	if err := run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx นี้จะถูก cancel เมื่อได้สัญญาณ Ctrl+C หรือ docker stop (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer closeAndLog("postgres", db.Close)

	redisClient, err := repository.NewRedis(ctx, cfg.RedisAddr)
	if err != nil {
		return err
	}
	defer closeAndLog("redis", redisClient.Close)

	// สร้างตาราง parcels ถ้ายังไม่มี (รันซ้ำได้ ไม่พัง)
	if err := repository.Migrate(ctx, db); err != nil {
		return err
	}

	// ประกอบชั้นต่างๆ เข้าด้วยกัน: repository -> service -> handler
	// สร้างที่นี่ที่เดียว ชั้นอื่นแค่รับของที่ต้องใช้ผ่าน New...() (dependency injection แบบง่าย)
	parcelRepo := repository.NewParcelRepository(db)
	parcelCache := repository.NewParcelCache(redisClient, cfg.ParcelCacheTTL)
	parcelService := service.NewParcelService(parcelRepo, parcelCache)
	parcelHandler := handler.NewParcelHandler(parcelService)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())  // log ทุก request ช่วย debug
	e.Use(middleware.Recover()) // ถ้าโค้ด panic จะตอบ 500 แทนที่ server จะล่ม

	healthHandler := handler.NewHealthHandler(db, redisClient)
	e.GET("/health", healthHandler.Check)
	parcelHandler.RegisterRoutes(e)

	// หน้าเว็บ Swagger UI สำหรับอ่านและลองยิง API: http://localhost:8080/swagger/index.html
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// เปิด server ใน goroutine แยก เพื่อให้ main รอสัญญาณปิดได้
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("backend listening on :%s", cfg.AppPort)
		if err := e.Start(":" + cfg.AppPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Println("shutting down...")
	}

	// Graceful shutdown: ให้ request ที่กำลังทำอยู่ทำให้เสร็จก่อน (รอสูงสุด 10 วินาที)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return e.Shutdown(shutdownCtx)
}

// closeAndLog ปิด resource และ log error ถ้ามี (ไม่กลืน error เงียบๆ)
func closeAndLog(name string, closeFn func() error) {
	if err := closeFn(); err != nil {
		log.Printf("close %s: %v", name, err)
	}
}
