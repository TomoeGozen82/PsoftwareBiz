package utils

import "zorua-api/internal/database"

type APIResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type SafeUser struct {
	Password         string `json:"password"`
	Concurrency      int    `json:"concurrency"`
	ConcurrencyInUse int    `json:"concurrency_in_use"`
	BandwidthTotal   int64  `json:"bandwidth_total"`
	BandwidthUsed    int64  `json:"bandwidth_used"`
	ExpiresAt        int64  `json:"expires_at"`
	Network          string `json:"network"`
}

func NewAPIResponse(status int, message string, data interface{}) APIResponse {
	return APIResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}
}

func ToSafeUser(user *database.User) *SafeUser {
	return &SafeUser{
		Password:         user.Password,
		Concurrency:      user.Concurrency,
		ConcurrencyInUse: user.ConcurrencyInUse,
		BandwidthTotal:   user.BandwidthTotal,
		BandwidthUsed:    user.BandwidthUsed,
		ExpiresAt:        user.ExpiresAt,
		Network:          user.Network,
	}
}
