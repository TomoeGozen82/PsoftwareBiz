package users

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"zorua-api/internal/database"
	"zorua-api/internal/utils"
)

type SetInput struct {
	Username         string `json:"username"`
	Password         string `json:"password,omitempty"`
	Concurrency      int    `json:"concurrency,omitempty"`
	ConcurrencyInUse int    `json:"concurrency_in_use,omitempty"`
	BandwidthTotal   int64  `json:"bandwidth_total,omitempty"`
	BandwidthUsed    int64  `json:"bandwidth_used,omitempty"`
	ExpiresAt        int64  `json:"expires_at,omitempty"`
	Network          string `json:"network,omitempty"`
}

func (r *Route) Set(c *gin.Context) {
	var input SetInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewAPIResponse(
			http.StatusBadRequest,
			"Invalid input",
			nil,
		))
		return
	}

	err := db.Set(input.Username, &database.User{
		Password:         input.Password,
		Concurrency:      input.Concurrency,
		ConcurrencyInUse: input.ConcurrencyInUse,
		BandwidthTotal:   input.BandwidthTotal,
		BandwidthUsed:    input.BandwidthUsed,
		ExpiresAt:        input.ExpiresAt,
		Network:          input.Network,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.NewAPIResponse(
			http.StatusInternalServerError,
			"Failed to set user",
			nil,
		))
		return
	}

	c.JSON(http.StatusOK, utils.NewAPIResponse(
		http.StatusOK,
		"User set successfully",
		nil,
	))
}
