package response

import "github.com/labstack/echo/v5"

// Body defines the standard JSON response structure for both success and error responses.
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Detail  any    `json:"detail,omitempty"`
}

// Success sends a standardized JSON success response with the given HTTP status code.
func Success(c *echo.Context, statusCode int, message string, data any) error {
	return c.JSON(statusCode, Body{
		Code:    statusCode,
		Message: message,
		Data:    data,
	})
}

// OK sends a 200 OK standardized JSON response.
func OK(c *echo.Context, message string, data any) error {
	return Success(c, 200, message, data)
}

// Created sends a 201 Created standardized JSON response.
func Created(c *echo.Context, message string, data any) error {
	return Success(c, 201, message, data)
}

// Error sends a standardized JSON error response with an optional detail payload.
func Error(c *echo.Context, statusCode int, message string, detail ...any) error {
	body := Body{
		Code:    statusCode,
		Message: message,
	}
	if len(detail) > 0 && detail[0] != nil {
		body.Detail = detail[0]
	}
	return c.JSON(statusCode, body)
}
