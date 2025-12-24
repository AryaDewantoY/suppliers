package utils

import "github.com/gofiber/fiber/v2"

type ErrField map[string]any

type APIResponse struct {
	Body   any        `json:"body"`
	Detail any        `json:"detail"`
	Status *APIStatus `json:"status"`
}

type APIStatus struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Error   *fiber.Error `json:"-"`
}

func (d *APIStatus) WithMessage(message string) *APIStatus {
	d.Message = message
	return d
}
