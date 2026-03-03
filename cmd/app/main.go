package main

import (
	"log"
	"net/http"

	usecases "github.com/kirillkuzin/go-ddd-template/internal/application/user"
	"github.com/kirillkuzin/go-ddd-template/internal/infrastructure/http/handler"
)

func main() {
	// TODO: wire up real DB connection
	// db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	// repo := postgres.NewUserRepository(db)

	// For now: in-memory stub (replace with real repo)
	repo := &stubUserRepo{}

	registerUC := usecases.NewRegisterUserUseCase(repo)
	userHandler := handler.NewUserHandler(registerUC)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", userHandler.Register)

	log.Println("Server started on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
