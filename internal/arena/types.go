// Package arena coordinates the runtime work surrounding a card match.
package arena

import (
	"context"
	"errors"
	"fmt"
)

type Segment struct {
	MatchID  string
	PlayerID string
	Version  uint64
	Payload  []byte
}

func CloneSegment(segment Segment) Segment {
	segment.Payload = append([]byte(nil), segment.Payload...)
	return segment
}

type Source interface {
	Load(context.Context, string) (Segment, error)
}

type Policy interface {
	Check(Segment) error
}

type PolicyFunc func(Segment) error

func (f PolicyFunc) Check(segment Segment) error { return f(segment) }

type optionalPolicy struct{}

func (p *optionalPolicy) Check(segment Segment) error {
	if p == nil {
		panic("optional replay policy is nil")
	}
	return nil
}

func OptionalPolicy(enabled bool) Policy {
	if !enabled {
		var policy *optionalPolicy
		return policy
	}
	return PolicyFunc(func(segment Segment) error {
		if segment.MatchID == "" {
			return errors.New("match id is required")
		}
		return nil
	})
}

type DeliveryError struct {
	Temporary  bool
	RetryAfter int
	Err        error
}

func (e *DeliveryError) Error() string {
	return fmt.Sprintf("delivery failed: %v", e.Err)
}

func (e *DeliveryError) Unwrap() error { return e.Err }

func IsTemporary(err error) bool {
	var deliveryErr *DeliveryError
	return errors.As(err, &deliveryErr) && deliveryErr.Temporary
}

type Publisher interface {
	Publish(context.Context, string, Segment) error
}
