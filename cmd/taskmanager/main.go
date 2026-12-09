// Package main is the entry point for the Go program. It contains the main function
// that is automatically executed when the program is run. This package serves as the
// starting point and control center of the entire application.
package main

import (
	"context"
	"log"

	"github.com/paintmeyellow/taskmanager/internal/config"
	"github.com/paintmeyellow/taskmanager/internal/app"
	"github.com/paintmeyellow/terra/pkg/db"
	"github.com/paintmeyellow/terra/pkg/server"
)

func main() {
	conf, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %s", err)
	}

	ctx := context.Background()
	pg := db.NewPostgres()
	if err := pg.Open(ctx, db.DefaultConnector(conf.Postgres.DSN())); err != nil {
		log.Fatal(err)
	}
	defer pg.Close()

	application := app.New(
		server.NewGRPCServer(conf.GRPCServer.Port),
		server.NewGatewayServer(conf.GatewayServer.Port, conf.GRPCServer.Port),
		server.NewDebugServer(conf.DebugServer.Port),
		pg,
	)

	if err := application.RegisterServices(); err != nil {
		log.Fatalf("register services: %s", err)
	}

	if err := application.Start(ctx); err != nil {
		log.Fatalf("start application: %s", err)
	}
}
