package recipes

import (
	"log"
	"net/http"
	"strconv"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/gin-gonic/gin"
)

func (h *Handler) DeleteRecipe(ctx *gin.Context) {
	//This should be alot like Update.

	//Obtain id parameter from URI
	rawId := ctx.Params.ByName("id")

	//Validate ID URI param
	//require id to be set
	if rawId == "" {
		//return invalid params
		log.Println("No ID param specified for DELETE request")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": handlerResponses.ResponseErrorNoParamId,
		})
		return
	}
	//Validate param. Can only be a number. If not, error out as bad request
	id, err := strconv.ParseInt(rawId, 10, 64)
	if err != nil {
		log.Println("Not a valid number provided for id param, telling user")
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": handlerResponses.ResponseErrorInvalidParamId,
		})
		return
	}

	//Delete the entry from the database
	rowsAffected, err := h.Store.DeleteRecipe(id)
	if err != nil {
		// log.Println("Encountered an error deleting the recipe: ", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": handlerResponses.ResponseErrorInternal,
		})
		return
	}

	//return invalid params if id didn't exist in the system
	//Like with the UPDATE query, we can handle a non-existant supplied id if there were no rows affected by the query.
	if rowsAffected == 0 {
		log.Println("No rows affected, so the Id provided doesn't exist, telling user")
		ctx.Status(http.StatusNotFound)
		return
	}

	//return success response
	ctx.Status(http.StatusNoContent)
}
