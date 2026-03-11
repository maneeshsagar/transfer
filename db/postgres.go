package db

import (
	"fmt"
	"log"
	"time"

	"github.com/maneeshsagar/transfer/models"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() (*gorm.DB, error) {
	dsn := GetDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	log.Printf("connected to postgres at %s:%s/%s",
		viper.GetString("PGHOST"), viper.GetString("PGPORT"), viper.GetString("PGDATABASE"))

	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.Wallet{}, &models.Transfer{}, &models.Ledger{})
}

func GetDSN() string {
	host := viper.GetString("PGHOST")
	port := viper.GetString("PGPORT")
	user := viper.GetString("PGUSER")
	password := viper.GetString("PGPASSWORD")
	dbName := viper.GetString("PGDATABASE")
	sslmode := viper.GetString("PGSSLMODE")

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		user,
		password,
		dbName,
		sslmode,
	)
}
