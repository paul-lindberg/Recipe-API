package recipes

import (
	"log"
	"net/http"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/SuperNinjaFat/Recipe-API/lib/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateRecipe(ctx *gin.Context) {
	//obtain request body
	var requestBody models.RecipeRequestBody
	err := ctx.ShouldBind(&requestBody)
	if err != nil {
		log.Println("Encountered an error binding JSON: ", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": handlerResponses.ResponseErrorInvalidJSON})
		return
	}
	if errorMessage := requestBody.Validate(); errorMessage != "" {
		log.Println("Request body not valid, returning error: ", errorMessage)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": errorMessage,
		})
		return
	}
	//add into the database
	id, err := h.Store.CreateRecipe(requestBody.Name, requestBody.Description)
	if err != nil {
		log.Println("Encountered an error inserting recipe: ", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": handlerResponses.ResponseErrorInternal,
		})
		return
	}

	//return the id of the recipe we created. This may be useful for frontend interfaces that may want to reference the new entry (redirect to a new page, highlight it in a list, etc)
	ctx.JSON(http.StatusCreated, gin.H{
		"id": id,
	})
}
