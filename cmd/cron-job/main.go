package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	app, err := InitializeApp()
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	if err := app.Database.Connect(ctx); err != nil {
		app.Logger.Fatal("failed to connect to database", err)
	}
	defer app.Database.Disconnect()

	if err := app.Cache.Connect(ctx); err != nil {
		app.Logger.Fatal("failed to connect to redis", err)
	}
	defer app.Cache.Disconnect()

	app.Scheduler.Start(ctx)
	defer app.Scheduler.Stop()

	if err := app.Server.Start(ctx); err != nil {
		app.Logger.Fatal("failed to start server", err)
	}

	app.Logger.Info("application started successfully")

	<-sigChan
	app.Logger.Info("shutting down application...")
}
