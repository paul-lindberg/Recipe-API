package routes

import (
	"github.com/gin-gonic/gin"
)

func SetUpResources(Engine *gin.Engine) {
	setUpRecipeRoutes(Engine)
}
