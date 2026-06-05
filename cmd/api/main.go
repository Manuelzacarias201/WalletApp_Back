package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"walletapi/internal/adapters/handlers/http/handlers"
	mysqlrepo "walletapi/internal/adapters/repositories/mysql"
	"walletapi/internal/core/services"
	"walletapi/middlewares"
)

func main() {
	_ = godotenv.Load()
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	if os.Getenv("JWT_SECRET") == "" {
		log.Println("[WARN] JWT_SECRET is not set. Using default secret; set JWT_SECRET for production.")
	}

	// Use a full DSN if provided, otherwise build it from individual MySQL values.
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		mysqlUser := os.Getenv("MYSQL_USER")
		if mysqlUser == "" {
			mysqlUser = "root"
		}
		mysqlPassword := os.Getenv("MYSQL_PASSWORD")
		mysqlHost := os.Getenv("MYSQL_HOST")
		if mysqlHost == "" {
			mysqlHost = "127.0.0.1"
		}
		mysqlPort := os.Getenv("MYSQL_PORT")
		if mysqlPort == "" {
			mysqlPort = "3306"
		}
		mysqlDB := os.Getenv("MYSQL_DATABASE")
		if mysqlDB == "" {
			mysqlDB = "wallet_db"
		}
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", mysqlUser, mysqlPassword, mysqlHost, mysqlPort, mysqlDB)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	// set sane limits
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("[ERROR] Failed to connect to database: %v", err)
	}
	log.Println("[INFO] Database connection successful")

	userRepo := mysqlrepo.NewMySQLUserRepository(db)
	userService := services.NewUserService(userRepo)
	authHandler := handlers.NewAuthHandler(userService)
	log.Println("[INFO] Auth handler initialized")

	txRepo := mysqlrepo.NewMySQLTransactionRepository(db)
	txService := services.NewTransactionService(txRepo)
	txHandler := handlers.NewTransactionHandler(txService)
	log.Println("[INFO] Transaction handler initialized")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/register", authHandler.HandleRegister)
	mux.HandleFunc("/api/auth/login", authHandler.HandleLogin)
	mux.Handle("/api/transactions", middlewares.AuthMiddleware(txHandler.HandleTransactions))
	mux.Handle("/api/transactions/", middlewares.AuthMiddleware(txHandler.HandleTransactionByID))
	log.Println("[INFO] Routes registered")

	handler := corsMiddleware(mux)

	addr := ":" + port
	log.Printf("[INFO] Wallet API starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("[ERROR] Server failed: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[REQUEST] %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
