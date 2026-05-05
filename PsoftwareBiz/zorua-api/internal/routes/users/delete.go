package users

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"zorua-api/internal/utils"
)

type DeleteInput struct {
	Key string `json:"key" binding:"required"`
}

func (r *Route) Delete(c *gin.Context) {
	var input GetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
			http.StatusBadRequest,
			"Invalid input",
			nil,
		))
		return
	}

	err := db.Delete(input.Key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewAPIResponse(
			http.StatusInternalServerError,
			"Failed to delete user",
			nil,
		))
		return
	}

	response := utils.NewAPIResponse(
		http.StatusOK,
		"User deleted successfully",
		nil,
	)

	c.JSON(200, response)
}
