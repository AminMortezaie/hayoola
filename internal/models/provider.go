package models

import "context"

type Provider interface {
	Embed(context.Context, string) ([]float32, error)
	Chat(context.Context, string) (string, error)
}
