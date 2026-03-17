package db

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

//We need the subpackages "file" and "postgres" in order to load migrations from a file and to connect to postgres
//initialize migrations instance off of existing db instance.
//verify migration version and that there isn't any issues. Otherwise, error out
//migrate up the database

type MigrationConfig struct {

	//Used to define the migrations schema with a unique name to avoid conflicts with other apps
	SchemaName string

	//Folder path for migration SQL files for this app
	MigrationsPath string
}

var migrationsConfig *MigrationConfig

var migrateObject *migrate.Migrate

const schemaPostfix = "_schema_migrations"

func setMigrationConfig(mc *MigrationConfig) {
	migrationsConfig = mc
}

func initializeMigrations() {
	//set up migrateObject
	var err error

	//Set up migrations driver
	instance, err := postgres.WithInstance(Database, &postgres.Config{
		MigrationsTable: migrationsConfig.SchemaName + schemaPostfix,
	})
	if err != nil {
		log.Fatal("Encountered an error setting up postgres migrations driver, aborting startup:", err)
	}

	//Set up migrations object with our migrations folder and the existing db connection
	migrateObject, err = migrate.NewWithDatabaseInstance("file://"+migrationsConfig.MigrationsPath, dbName, instance)
	if err != nil {
		// Throw a warning about verifying migration file path settings.
		var pathError *fs.PathError
		if errors.As(err, &pathError) {
			log.Println("Make sure to verify RECIPEAPI_MIGRATIONS_MIGRATIONSPATH env setting and migration file path itself.")
		}
		log.Fatal("Encountered an error setting up migrate object, aborting startup:", err)
	}
}

var migrationVersion uint

// validateMigrations checks the status of database migrations to ensure they are valid and up-to-date.
// It is typically used to verify that all required migrations have been applied before proceeding with
// database operations.
func validateMigrations() {
	//check version and dirty
	var dirty bool
	var err error
	migrationVersion, dirty, err = migrateObject.Version()
	log.Println("On migrationVersion", migrationVersion)
	if err == migrate.ErrNilVersion {
		// No migrations have been run yet - this is expected for a fresh database
		log.Println("No migrations found in database. Will apply all migrations.")
		return
	}
	if err != nil {
		log.Fatal("Encountered an error obtaining dirty/version info, aborting startup:", err)
	}
	//if dirty, announce and abort.
	if dirty == true {
		log.Fatal("Database is dirty, aborting startup")
	}
	//In a larger-scale project where you'd have multiple apps, we'd ideally have migrations handled externally in a CLI in a docker project.
}
func runMigrations() {
	//run migrations (Up)
	err := migrateObject.Up()
	if err == migrate.ErrNoChange {
		log.Println("No migrations applied.")
	} else if err != nil {
		log.Fatal("Encountered an error migrating up, aborting startup:", err)
	} else {
		// Get the new version after successful migration
		newVersion, _, _ := migrateObject.Version()
		log.Println("Migration to version", newVersion, "completed successfully")
	}
}

// uninstallMigrations completely removes all migrations and the schema.
// This is useful for cleaning up your development workspace.
// WARNING: This will DELETE ALL DATA in the schema!
func uninstallMigrations() {
	log.Println("Starting migration uninstall process...")

	// Run all down migrations to properly clean up
	err := migrateObject.Down()
	if err != nil && err != migrate.ErrNoChange {
		log.Println("Warning: Error running down migrations:", err)
		log.Println("Continuing with cleanup...")
	} else if err == migrate.ErrNoChange {
		log.Println("No down migrations to run.")
	} else {
		log.Println("Down migrations completed successfully.")
	}

	// Drop the schema_migrations table
	_, err = Database.Exec("DROP TABLE IF EXISTS " + migrationsConfig.SchemaName + schemaPostfix)
	if err != nil {
		log.Println("Error dropping "+migrationsConfig.SchemaName+schemaPostfix+" table:", err)
	} else {
		log.Println(migrationsConfig.SchemaName + schemaPostfix + " table dropped successfully.")
	}

	// Drop the application schema
	DropSchema()

	log.Println("Uninstall complete. Database is clean.")
}

func HandleMigrations(mc *MigrationConfig) {
	setMigrationConfig(mc)
	initializeMigrations()

	// If set to, uninstall all migrations and clean up the database
	if len(os.Args) > 1 {
		for _, arg := range os.Args {
			if arg == "uninstall" || arg == "u" {
				uninstallMigrations()
				os.Exit(0)
			}
		}
	}

	validateMigrations()
	runMigrations()
}
