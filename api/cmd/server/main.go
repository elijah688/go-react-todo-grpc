package main

import (
	"api/internal/config"
	"api/internal/corse"
	"api/internal/gen/v1/todov1connect"
	"api/internal/repository"
	"api/internal/service"
	"context"
	"log"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
	"connectrpc.com/validate"
)

func main() {
	ctx := context.Background()
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}
	repo, err := repository.New(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	if err := repo.ApplyMig(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Successfully applied migrations.")

	todoService := service.New(repo)

	mux := http.NewServeMux()

	reflector := grpcreflect.NewStaticReflector(todov1connect.TodoServiceName)
	mux.Handle(grpcreflect.NewHandlerV1(reflector))
	mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector))

	path, handler := todov1connect.NewTodoServiceHandler(
		todoService,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, handler)
	mux.Handle("/healtz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":"ok"}`))
	}))

	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      cfg.ServerAddress,
		Handler:   corse.CorseMiddleware(mux),
		Protocols: p,
	}
	s.ListenAndServe()
}
