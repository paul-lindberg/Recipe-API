package recipes

import (
	"log"
	"net/http"
	"strconv"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) UpdateRecipe(ctx *gin.Context) {
	//obtain ID from URI params
	rawId := ctx.Params.ByName("id")

	//Validate ID URI param
	//require id to be set
	if rawId == "" {
		//return invalid params
		log.Println("No ID param specified for PUT request")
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

	//obtain request body from json input for what we want updated
	var requestBody models.PatchRecipeRequestBody
	err = ctx.ShouldBind(&requestBody)
	if err != nil {
		log.Println("Encountered an error binding JSON: ", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": handlerResponses.ResponseErrorInvalidJSON})
		return
	}

	//require submitting Name and Descriptions
	if errorMessage := requestBody.Validate(); errorMessage != "" {
		log.Println("RequestBody encountered a validation error: ", errorMessage)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": errorMessage,
		})
		return
	}

	//Query the database for updating the columns for the entry
	rowsAffected, err := h.Store.UpdateRecipe(id, requestBody.Name, requestBody.Description)
	if err != nil {
		// log.Println("Encountered an error updating the Recipe: ", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": handlerResponses.ResponseErrorInternal,
		})
		return
	}

	//return invalid params if id didn't exist in the system
	//We can do this by checking against it successfully updating the row. It will only not update the row if it didn't exist.
	if rowsAffected == 0 {
		log.Println("No rows affected, so the Id provided doesn't exist, telling user")
		//Using a 404 error here because the actual object doesn't exist in the database. A 204 wouldn't be used here
		//because that means that there's no content to return (the entry in the database exists, but there's no content available for it.)
		ctx.Status(http.StatusNotFound)
		return
	}

	//return a success response
	ctx.Status(http.StatusNoContent)
}
