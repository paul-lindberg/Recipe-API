package store

import (
	"fmt"
	"log"
	"strings"

	"github.com/SuperNinjaFat/Recipe-API/lib/models"
)

// define a recipe store interface here. This should hold all of the database querying functions.
// This will allow creating real and test interfaces of both.
// All these are are the queries used by the handlers.
type RecipeStore interface {
	GetAllRecipes() ([]models.Recipe, error)
	GetRecipe(id int64) (*models.Recipe, error)
	CreateRecipe(name string, description string) (int64, error)
	UpdateRecipe(id int64, name *string, description *string) (int64, error)
	DeleteRecipe(id int64) (int64, error)
}

func (s *PostgresStore) GetAllRecipes() ([]models.Recipe, error) {
	rows, err := s.db.Query(`SELECT id, "name", description, created_at FROM recipes`)
	if err != nil {
		log.Println("Encountered an error selecting all recipes from the database, returning error message to user: ", err)
		return nil, err
	}
	var recipes []models.Recipe
	for rows.Next() {
		var recipe models.Recipe
		err := rows.Scan(&recipe.Id, &recipe.Name, &recipe.Description, &recipe.CreatedOn)
		if err != nil {
			log.Println("Encountered an error scanning row: ", err)
		} else {
			log.Println("id:", recipe.Id, "name:", recipe.Name, "description:", recipe.Description, "createdOn:", recipe.CreatedOn)
		}
		recipes = append(recipes, recipe)
	}
	return recipes, err
}

func (s *PostgresStore) GetRecipe(id int64) (*models.Recipe, error) {
	row := s.db.QueryRow(`SELECT id, "name", description, created_at FROM recipes WHERE id=$1`, id)
	var recipe models.Recipe
	err := row.Scan(&recipe.Id, &recipe.Name, &recipe.Description, &recipe.CreatedOn)
	return &recipe, err
}

func (s *PostgresStore) CreateRecipe(name string, description string) (int64, error) {
	var id int64
	err := s.db.QueryRow(
		`insert into recipes ("name", description)
		values ($1, $2)
		returning id;`,
		name, description).Scan(&id)
	return id, err
}

func (s *PostgresStore) UpdateRecipe(id int64, name *string, description *string) (int64, error) {
	//Build query out of what was provided to be updated
	query := `UPDATE recipes SET`
	args := []any{}
	argCount := 1
	if name != nil {
		args = append(args, *name)
		query += fmt.Sprintf(" name=$%d,", argCount)
		argCount++
	}
	if description != nil {
		args = append(args, *description)
		query += fmt.Sprintf(" description=$%d,", argCount)
		argCount++
	}
	//add to query
	query = strings.TrimSuffix(query, ",") + fmt.Sprintf(` WHERE id=$%d;`, argCount)
	args = append(args, id)

	result, err := s.db.Exec(query, args...)
	if err != nil {
		log.Println("Encountered an error querying to update the recipe: ", err)
		return 0, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Println("Encountered an error accessing rows affected: ", err)
	}
	return rowsAffected, err
}

func (s *PostgresStore) DeleteRecipe(id int64) (int64, error) {
	//Delete the entry from the database
	result, err := s.db.Exec(`DELETE FROM recipes WHERE id=$1`, id)
	if err != nil {
		log.Println("Encountered an error querying delete: ", err)
		return 0, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Println("Encountered an error accessing rows affected: ", err)
	}
	return rowsAffected, err
}
