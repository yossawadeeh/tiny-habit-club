package routers

import (
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/shared/response"
)

// Shorthands for route.Doc(...) (engine/base OpenAPI, ADR 0003).
var (
	tag   = engine.Tags
	sum   = engine.Summary
	desc  = engine.Description
	errOf = func(status int) engine.RouteOption { return engine.Out[response.Error](status) }
)

func item[T any](status int) engine.RouteOption  { return engine.Out[response.Item[T]](status) }
func items[T any](status int) engine.RouteOption { return engine.Out[response.Items[T]](status) }
func body[T any]() engine.RouteOption            { return engine.In[T]() }
