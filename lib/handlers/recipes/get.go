package recipes

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/gin-gonic/gin"
)

func (h *Handler) GetRecipe(ctx *gin.Context) {
	//obtain ID from URI params
	rawId := ctx.Param("id")

	//Validate ID URI param
	//No empty ID check because we shouldn't ever expect an empty id; The routing will reroute to the GetAllRecipes handler in that case.
	//Validate param. Can only be a number. If not, error out as bad request
	id, err := strconv.ParseInt(rawId, 10, 64)
	if err != nil {
		log.Println("Not a valid number provided for id param, telling user")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": handlerResponses.ResponseErrorInvalidParamId,
		})
		return
	}

	//Query for the Recipe
	recipe, err := h.Store.GetRecipe(id)

	//return with code for non-existant ID
	if err == sql.ErrNoRows {
		log.Println("No rows returned, telling user")
		//Using a 404 error here because the actual object doesn't exist in the database. A 204 wouldn't be used here
		//because that means that there's no content to return (the entry in the database exists, but there's no content available for it.)
		ctx.Status(http.StatusNotFound)
		return
	} else if err != nil {
		log.Println("Encountered an error querying to get the recipe: ", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": handlerResponses.ResponseErrorInternal,
		})
		return
	}

	//return the recipe object obtained from the database
	ctx.JSON(http.StatusOK, recipe)
}
