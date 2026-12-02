// Package response writes responses in banana's envelope (engine/base, ADR 0003)
// and turns AppError into the envelope's error part.
package response

import (
	"net/http"

	"tiny-habit-club/api/internal/engine"
	apperror "tiny-habit-club/api/shared/error"
)

// OK writes 200 with a single item: {"apiVersion","data":{"item":...}}.
func OK(c *engine.Context, item any) { c.OK(engine.Data{Item: item}) }

// Created writes 201 with a single item.
func Created(c *engine.Context, item any) { c.Created(engine.Data{Item: item}) }

// List writes 200 with items: {"apiVersion","data":{"items":[...]}}.
func List[T any](c *engine.Context, items []T) {
	if items == nil {
		items = []T{}
	}
	c.OK(engine.Data{Items: items})
}

// Fail writes the error envelope with the AppError's code and Thai message.
// Anything that is not an AppError becomes 500; its details go to the request
// log (c.Errors), never to the client.
func Fail(c *engine.Context, err error) {
	ae, ok := apperror.As(err)
	if !ok {
		ae = apperror.Internal(err)
	}
	if ae.HTTPStatus >= http.StatusInternalServerError && ae.Err != nil {
		_ = c.Context.Error(ae.Err)
	}
	c.Fail(ae.HTTPStatus, ae.Code, ae.Message)
}

// Item documents a single-item response for API docs (route.Doc Out[...]).
type Item[T any] struct {
	APIVersion string `json:"apiVersion" example:"1.0.0"`
	Data       struct {
		Item T `json:"item"`
	} `json:"data"`
}

// Items documents a list response.
type Items[T any] struct {
	APIVersion string `json:"apiVersion" example:"1.0.0"`
	Data       struct {
		Items []T `json:"items"`
	} `json:"data"`
}

// Error documents an error response.
type Error = engine.ErrorResponse
