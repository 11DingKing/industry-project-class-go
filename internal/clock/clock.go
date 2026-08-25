package clock

import "time"

type Clock interface{ Now() time.Time }
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

type Fixed struct{ Value time.Time }

func (f Fixed) Now() time.Time                     { return f.Value }
func Since(c Clock, start time.Time) time.Duration { return c.Now().Sub(start) }
func Expired(c Clock, deadline time.Time) bool     { return !c.Now().Before(deadline) }
