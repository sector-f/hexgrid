package genopts

import (
	"context"
	"fmt"
)

type noticeKey struct{}

// WithNotices returns a context whose generation calls report each adjustment
// that a generator makes to the options, such as a line weight that it lowers.
// It calls notify with one sentence for each adjustment. Without WithNotices,
// the generators make the same adjustments silently.
func WithNotices(ctx context.Context, notify func(string)) context.Context {
	return context.WithValue(ctx, noticeKey{}, notify)
}

// Notify reports an adjustment to the function that WithNotices put in ctx, if
// there is one.
func Notify(ctx context.Context, message string) {
	if notify, ok := ctx.Value(noticeKey{}).(func(string)); ok {
		notify(message)
	}
}

// NotifyFewerContacts reports that a generator placed fewer power contacts along
// an edge than the options request. It does nothing if the counts are equal.
func NotifyFewerContacts(ctx context.Context, edge string, placed, requested int) {
	if placed < requested {
		Notify(ctx, fmt.Sprintf("Only %d of the %d %s contacts fit.", placed, requested, edge))
	}
}
