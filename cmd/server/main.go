package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"training-calendar/internal/config"
	"training-calendar/internal/handlers"
	"training-calendar/internal/middleware"
	"training-calendar/internal/repository"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	m, err := migrate.New("file://migrations", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Ошибка инициализации миграций:", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("Ошибка применения миграций:", err)
	}
	log.Println("Миграции применены")

	repo := repository.New(db)
	repo.EnsureDefaultUsers()

	userHandler := handlers.NewUserHandler(repo)
	trainingHandler := handlers.NewTrainingHandler(repo)

	// Вспомогательная функция для извлечения пользователя из заголовка
	extractUser := func(next http.HandlerFunc) http.HandlerFunc {
		return middleware.ExtractUser(next, repo)
	}

	mux := http.NewServeMux()

	// Публичные маршруты (без аутентификации)
	mux.HandleFunc("GET /api/users", userHandler.GetUsers)

	// Маршруты, требующие аутентификации (ExtractUser + проверка роли)
	mux.HandleFunc("POST /api/trainings", extractUser(middleware.RequireAdmin(trainingHandler.CreateTraining)))
	mux.HandleFunc("GET /api/trainings", extractUser(trainingHandler.ListTrainings))
	mux.HandleFunc("GET /api/trainings/{id}", extractUser(trainingHandler.GetTraining))
	mux.HandleFunc("PUT /api/trainings/{id}", extractUser(middleware.RequireAdmin(trainingHandler.UpdateTraining)))
	mux.HandleFunc("POST /api/trainings/{id}/enroll", extractUser(middleware.RequireEmployee(trainingHandler.Enroll)))
	mux.HandleFunc("POST /api/trainings/{id}/cancel-enroll", extractUser(middleware.RequireEmployee(trainingHandler.CancelEnroll)))
	mux.HandleFunc("GET /api/trainings/{id}/enrollments", extractUser(middleware.RequireAdmin(trainingHandler.GetEnrollments)))
	mux.HandleFunc("GET /api/trainings/my-enrollments", extractUser(middleware.RequireEmployee(trainingHandler.GetMyEnrollments)))
	mux.HandleFunc("DELETE /api/enrollments/{enrollment_id}", extractUser(middleware.RequireAdmin(trainingHandler.DeleteEnrollment)))
	mux.HandleFunc("PUT /api/enrollments/{id}", extractUser(middleware.RequireAdmin(trainingHandler.UpdateEnrollment)))
	mux.HandleFunc("DELETE /api/trainings/{id}", extractUser(middleware.RequireAdmin(trainingHandler.DeleteTraining)))


	// Статика и SPA fallback
	fs := http.FileServer(http.Dir("./web"))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Для корневого пути отдаём index.html
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./web/index.html")
			return
		}
		// Пытаемся найти файл
		if _, err := os.Stat("./web" + r.URL.Path); err == nil {
			fs.ServeHTTP(w, r)
		} else {
			// Если файл не найден, отдаём index.html (для SPA роутинга)
			http.ServeFile(w, r, "./web/index.html")
		}
	}))

	handler := middleware.Logging(middleware.CORS(mux))

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Сервер запущен на порту %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Ошибка запуска сервера:", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
	log.Println("Останавливаю сервер...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Ошибка при остановке:", err)
	}
	log.Println("Сервер остановлен")
}