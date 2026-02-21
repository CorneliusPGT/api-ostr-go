package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	handlers "test/internal/api"
	"test/internal/migrator"
	"test/internal/repository"
	department "test/internal/service/depService"
	employee "test/internal/service/empService"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "dept"
	}

	dbPass := os.Getenv("DB_PASSWORD")
	if dbPass == "" {
		dbPass = "dept"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "departments"
	}

	appPort := os.Getenv("PORT")
	if appPort == "" {
		appPort = "8080"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		dbHost, dbPort, dbUser, dbPass, dbName,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	if err := migrator.RunMigrations(dsn); err != nil {
		log.Printf("Предупреждение: миграции не применились полностью: %v", err)
	
	} else {
		log.Println("Миграции проверены и применены")
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Ошибка получения sql.DB: %v", err)
	}

	defer sqlDB.Close()
	router := chi.NewRouter()
	depRepo := repository.NewDepRepo(db)
	empRepo := repository.NewEmpRepo(db)
	depSvc := department.NewDepartmentService(depRepo, empRepo)
	empSvc := employee.NewEmployeeService(empRepo, depRepo)
	handler := handlers.NewHandler(depSvc, empSvc)

	router.Post("/departments", handler.CreateDepartment)
	router.Get("/departments/{id}", handler.GetDepartment)
	router.Patch("/departments/{id}", handler.UpdateDepartment)
	router.Delete("/departments/{id}", handler.DeleteDepartment)
	router.Post("/departments/{id}/employees", handler.CreateEmployee)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:    ":" + appPort,
		Handler: router,
	}

	go func() {
		log.Printf("Сервер запущен на :%s", appPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("listen error: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("Закрываем сервер...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Ошибка при закрытии сервера: %v", err)
	}

}
