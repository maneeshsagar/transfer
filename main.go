package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/maneeshsagar/transfer/config"
	"github.com/maneeshsagar/transfer/db"
	"github.com/maneeshsagar/transfer/handler"
	"github.com/maneeshsagar/transfer/repository"
	"github.com/maneeshsagar/transfer/service"
)

func main() {
	config.LoadConfig()

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("db connection failed: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	txm := db.NewTxManager(database)

	walletRepo := repository.NewWalletRepository(database)
	transferRepo := repository.NewTransferRepository(database)
	ledgerRepo := repository.NewLedgerRepository(database)

	svc := service.NewTransferService(walletRepo, transferRepo, ledgerRepo, txm)

	r := gin.Default()
	h := handler.NewHandler(svc)
	h.RegisterRoutes(r)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server: %v", err)
	}
}
