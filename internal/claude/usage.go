package claude

import (
	"context"
	"errors"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// Every call to Claude goes through send, so a meter can count calls and
// tokens and hold the day to a cap the learner sets.

// Meter counts Claude's use: Allow says whether another call fits today's
// cap, Used records a call's tokens.
type Meter interface {
	Allow() bool
	Used(model string, input, output int64)
}

// ErrDailyCap is returned once today's calls have reached the cap set in
// settings.
var ErrDailyCap = errors.New("today's Claude limit is reached (change it in settings, the , key at camp)")

// ErrTimedOut is returned when Claude's answer doesn't come within
// callTimeout, as on a connection that stalled.
var ErrTimedOut = errors.New("no answer from Claude in time: check the connection and try again")

// callTimeout bounds one call, retries included, so a stalled connection
// can't leave a screen waiting for good. A storyteller chapter, the
// longest reply, takes about 13s.
var callTimeout = 90 * time.Second

// send makes one call to Claude, within the meter's cap, and records it.
func (c *Client) send(ctx context.Context, params anthropic.MessageNewParams) (*anthropic.Message, error) {
	if c.Meter != nil && !c.Meter.Allow() {
		return nil, ErrDailyCap
	}
	callCtx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	msg, err := c.client.Messages.New(callCtx, params)
	if err != nil {
		if ctx.Err() == nil && errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrTimedOut
		}
		if c.server {
			err = serverError(err)
		}
		return nil, err
	}
	if c.Meter != nil {
		c.Meter.Used(string(params.Model), msg.Usage.InputTokens, msg.Usage.OutputTokens)
	}
	return msg, nil
}
