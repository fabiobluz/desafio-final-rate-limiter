package clock

import "time"

type Clock interface { Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func System() Clock { return systemClock{} }
