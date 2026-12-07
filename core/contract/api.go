// Package contract defines the trusted, statically linked runtime extension interfaces.
package contract

import "context"

type Message struct {
	Input  string
	Output string
	Axis   uint8
}
type Tool interface {
	Name() string
	Run(context.Context, string) (string, error)
}
type Register func(Tool) error
type Skill interface{ Register(Register) error }
type Provider interface {
	Respond(context.Context, []Message, string) (string, error)
}
