package users

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"zorua-api/internal/utils"
)

type GetInput struct {
	Key string `json:"key" binding:"required"`
}

func (r *Route) Get(c *gin.Context) {
	var input GetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
			http.StatusBadRequest,
			"Invalid input",
			nil,
		))
		return
	}

	user, err := db.Get(input.Key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewAPIResponse(
			http.StatusInternalServerError,
			"Failed to retrieve user",
			nil,
		))
		return
	}

	response := utils.NewAPIResponse(
		http.StatusOK,
		"User retrieved successfully",
		utils.ToSafeUser(user),
	)

	c.JSON(200, response)
}
