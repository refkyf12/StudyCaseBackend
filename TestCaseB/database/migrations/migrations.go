package migrations

import (
 "fmt"
 "log"

 "movieapi/database"
 "movieapi/models"
)

func Migration() {
 err := database.DB.AutoMigrate(
  &models.Movie{},

 )
 if err != nil {
  log.Fatal("Failed to migrate...")
 }

 fmt.Println("Migrated successfully")
}