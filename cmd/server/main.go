package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"todo_api/internal/handler"
	"todo_api/internal/logger"
	"todo_api/internal/repository"
	"todo_api/internal/router"
	"todo_api/internal/service"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func getEnv(key, defaultValue string) string {
	get := os.Getenv(key)
	if get == "" {
		return defaultValue
	}
	return get
}

// @title						TODO API
// @version					1.0
// @description				API для управления задачами.
// @host						localhost:8080
// @BasePath					/api/v1
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Введите "Bearer " и JWT-токен, полученный в /login или /register.
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}

	dbUrl := getEnv("DATABASE_URL", "")
	if dbUrl == "" {
		log.Fatal("Specify the URL for the database")
	}

	secret := getEnv("JWT_SECRET", "")
	if secret == "" {
		log.Fatal("Specify the secret JWT token")
	}

	env := getEnv("APP_ENV", "prod")
	sloger := logger.New(env)

	db, err := sql.Open("pgx", dbUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("error closing database connection: %v", err)
		}
	}()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	repo := repository.NewPostgresRepo(db)
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc, sloger)

	userRepo := repository.NewUserRepository(db)
	svcUser := service.NewUserService(userRepo, []byte(secret))
	authH := handler.NewAuthHandler(svcUser, sloger)

	r := router.NewRouter(sloger, h, authH, secret)

	ch := make(chan error)
	addr := getEnv("SERVER_ADDR", "localhost:8080")

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  45 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				log.Println("Finish work server")
				return
			}
			ch <- err
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-signals:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Println(err)
		}
	case c := <-ch:
		log.Fatal(c)
	}

}
