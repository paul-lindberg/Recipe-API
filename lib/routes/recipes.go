package routes

import (
	"github.com/SuperNinjaFat/Recipe-API/lib/db"
	recipeHandlers "github.com/SuperNinjaFat/Recipe-API/lib/handlers/recipes"
	"github.com/SuperNinjaFat/Recipe-API/lib/store"
	"github.com/gin-gonic/gin"
)

func setUpRecipeRoutes(Engine *gin.Engine) {
	//create router group
	recipeResource := Engine.Group("/recipes")

	//set up handler with Postgres store
	handler := &recipeHandlers.Handler{
		Store: store.NewPostgresStore(db.Database),
	}

	//Get
	recipeResource.GET("", handler.GetAllRecipes)
	recipeResource.GET("/", handler.GetAllRecipes)
	recipeResource.GET("/:id", handler.GetRecipe)

	//Create
	recipeResource.POST("", handler.CreateRecipe)
	recipeResource.POST("/", handler.CreateRecipe)

	//Update
	recipeResource.PATCH("", handler.UpdateRecipe)
	recipeResource.PATCH("/", handler.UpdateRecipe)
	recipeResource.PATCH("/:id", handler.UpdateRecipe)

	//Delete
	recipeResource.DELETE("", handler.DeleteRecipe)
	recipeResource.DELETE("/", handler.DeleteRecipe)
	recipeResource.DELETE("/:id", handler.DeleteRecipe)
}
