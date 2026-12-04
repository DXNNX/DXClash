// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package runctl

import (
	"context"
	"time"
)

type Stopped struct{}

func Sleep(ctx context.Context, seconds float64) {
	t := time.NewTimer(time.Duration(seconds * float64(time.Second)))
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
		panic(Stopped{})
	}
}

func Recover() {
	if r := recover(); r != nil {
		if _, ok := r.(Stopped); !ok {
			panic(r)
		}
	}
}
