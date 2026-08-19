package report

import "errors"

var ErrRetryable = errors.New("temporary publish failure")

type RetryExporter struct{ attempts, published int }

func NewRetryExporter() *RetryExporter { return &RetryExporter{} }
func (x *RetryExporter) Publish() error {
	x.attempts++
	if x.attempts == 1 {
		return ErrRetryable
	}
	x.published++
	return nil
}
func (x *RetryExporter) Published() int { return x.published }
func (x *RetryExporter) Ready() bool    { return x.published > 0 }
