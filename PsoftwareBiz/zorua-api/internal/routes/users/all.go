package users

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"zorua-api/internal/utils"
)

type UsersListResponse struct {
	Users []string `json:"users"`
}

func (r *Route) All(c *gin.Context) {
	keys, err := db.GetAllKeys()
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewAPIResponse(
			http.StatusInternalServerError,
			"Failed to retrieve users",
			nil,
		))
		return
	}

	response := utils.NewAPIResponse(
		http.StatusOK,
		"Users retrieved successfully",
		UsersListResponse{Users: keys},
	)

	c.JSON(200, response)
}
