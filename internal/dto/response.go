package dto

import "time"

type Response[T any] struct {
	Data    T              `json:"data,omitempty"`
	Info    map[string]any `json:"info,omitempty"`
	Time    time.Time      `json:"time"`
	TraceId string         `json:"trace_id"`
}
