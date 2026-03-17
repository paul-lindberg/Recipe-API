package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/SuperNinjaFat/Recipe-API/lib/config"

	"github.com/lib/pq"
)

// global db connection object
var Database *sql.DB

const defaultDbPort = "5432"
const defaultSchemaName = "recipeapi"

var dbName string

// SchemaName is the PostgreSQL schema used by this application.
// It is set from the RECIPEAPI_DB_SCHEMA env var (default: "recipeapi").
var SchemaName string

func InitializeDBConnection() {
	// Load DB credentials from env
	dbName = config.SetFromRequiredEnv("database name", "RECIPEAPI_DB_NAME")
	dbUser := config.SetFromRequiredEnv("database user", "RECIPEAPI_DB_USER")
	dbPassword := config.SetFromRequiredEnv("database password", "RECIPEAPI_DB_PASSWORD")

	dbPort := config.SetFromOptionalEnv("database port", "RECIPEAPI_DB_PORT", defaultDbPort)
	SchemaName = config.SetFromOptionalEnv("database schema", "RECIPEAPI_DB_SCHEMA", defaultSchemaName)

	connStr := fmt.Sprintf(
		"user=%s password=%s port=%s dbname=%s sslmode=disable options='-c search_path=%s,public'",
		dbUser, dbPassword, dbPort, dbName, SchemaName,
	)

	var err error
	Database, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error opening database connection: ", err)
	}
	log.Println("Database connection established.")
}

// CreateSchema creates the application schema if it doesn't already exist.
func CreateSchema() {
	_, err := Database.Exec("CREATE SCHEMA IF NOT EXISTS " + pq.QuoteIdentifier(SchemaName))
	if err != nil {
		log.Fatal("Error creating schema: ", err)
	}
	log.Println("Schema", SchemaName, "is ready.")
}

// DropSchema drops the application schema and all its objects.
// WARNING: This will DELETE ALL DATA in the schema!
func DropSchema() {
	_, err := Database.Exec("DROP SCHEMA IF EXISTS " + pq.QuoteIdentifier(SchemaName) + " CASCADE")
	if err != nil {
		log.Println("Error dropping schema: ", err)
	} else {
		log.Println("Schema", SchemaName, "dropped successfully.")
	}
}
