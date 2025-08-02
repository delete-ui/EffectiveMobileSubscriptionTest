package domain

import (
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Env         string        `yaml:"env"`
	LoggerLevel zapcore.Level `yaml:"loggerLevel"`
	ServerPort  string        `yaml:"serverPort"`
	Postgres    Postgres      `yaml:"postgres"`
}

type Postgres struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type SubscriptionInput struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba" binding:"required,uuid"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
}

type Subscription struct {
	ID          string `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
}

type SubscriptionUpdate struct {
	ServiceName *string `json:"service_name"`
	Price       *int    `json:"price"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type SubscriptionPaginationList struct {
	Limit  string `json:"limit"`
	Offset string `json:"offset"`
}

type SubscriptionCost struct {
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	UserID      *string `json:"user_id,omitempty" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	ServiceName *string `json:"service_name"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string `json:"error" example:"invalid request"`
	Message string `json:"message" example:"The request contains invalid parameters"`
}

// CostResponse represents subscription cost calculation result
type CostResponse struct {
	TotalCost int    `json:"total_cost" example:"12000"`
	Period    string `json:"period" example:"2023-01-01 to 2023-12-31"`
	UserID    string `json:"user_id,omitempty" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
}
