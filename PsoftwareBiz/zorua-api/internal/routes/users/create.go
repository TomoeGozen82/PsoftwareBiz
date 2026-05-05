package users

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"zorua-api/internal/utils"
)

type CreateInput struct {
	Username       string `json:"username"`
	Password       string `json:"password"`
	Concurrency    int    `json:"concurrency"`
	BandwidthTotal int64  `json:"bandwidth"`
	ExpiresAt      int64  `json:"expires_at"`
	Network        string `json:"network"`
}

func (r *Route) Create(c *gin.Context) {
	var input CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
			http.StatusBadRequest,
			"Invalid input",
			nil,
		))
		return
	}

	if input.Network != "v4" && input.Network != "v6" {
		c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
			http.StatusBadRequest,
			"Invalid network",
			nil,
		))
		return
	}

	if resp, err := db.Get(input.Username); err == nil {
		if resp != nil {
			c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
				http.StatusBadRequest,
				"User already exists",
				nil,
			))
			return
		}
	}

	err := db.Set(input.Username, &utils.SafeUser{
		Password:         input.Password,
		Concurrency:      input.Concurrency,
		ConcurrencyInUse: 0,
		BandwidthTotal:   input.BandwidthTotal,
		BandwidthUsed:    0,
		ExpiresAt:        input.ExpiresAt,
		Network:          input.Network,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewAPIResponse(
			http.StatusInternalServerError,
			"Failed to create user",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, utils.NewAPIResponse(
		http.StatusOK,
		"User created",
		nil,
	))
}
