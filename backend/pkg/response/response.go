package response

import (
	"github.com/gofiber/fiber/v2"
)

type Meta struct {
	NextCursor *string `json:"next_cursor,omitempty"`
	Total      *int64  `json:"total,omitempty"`
}

type SuccessResponse struct {
	Data interface{} `json:"data"`
	Meta *Meta       `json:"meta,omitempty"`
}

type ErrorDetail struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func JSON(c *fiber.Ctx, statusCode int, data interface{}, meta ...*Meta) error {
	resp := SuccessResponse{
		Data: data,
	}
	if len(meta) > 0 && meta[0] != nil {
		resp.Meta = meta[0]
	}
	return c.Status(statusCode).JSON(resp)
}

func OK(c *fiber.Ctx, data interface{}, meta ...*Meta) error {
	return JSON(c, fiber.StatusOK, data, meta...)
}

func Created(c *fiber.Ctx, data interface{}) error {
	return JSON(c, fiber.StatusCreated, data)
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

func Error(c *fiber.Ctx, statusCode int, code, message string, details ...interface{}) error {
	var detailData interface{} = fiber.Map{}
	if len(details) > 0 && details[0] != nil {
		detailData = details[0]
	}

	return c.Status(statusCode).JSON(ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: detailData,
		},
	})
}
