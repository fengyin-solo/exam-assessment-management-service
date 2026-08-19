package proctor

import "context"

type Transport interface {
	Deliver(context.Context, string) error
}
