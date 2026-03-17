package recipes

import (
	"net/http"

	handlerResponses "github.com/SuperNinjaFat/Recipe-API/lib/handler"
	"github.com/gin-gonic/gin"
)

func (h *Handler) GetAllRecipes(ctx *gin.Context) {
	// Create recipe objects from database query
	recipes, err := h.Store.GetAllRecipes()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": handlerResponses.ResponseErrorInternal,
		})
		return
	}

	// Return list of recipes
	ctx.JSON(http.StatusOK, gin.H{
		"recipes": recipes,
	})
}
