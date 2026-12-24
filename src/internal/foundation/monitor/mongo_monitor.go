package monitor

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/v2/event"
)

func (m *Monitor) MongoCommandMonitor() *event.CommandMonitor {
	var collections sync.Map

	take := func(requestID int64) string {
		value, ok := collections.LoadAndDelete(requestID)
		if !ok {
			return "unknown"
		}
		return value.(string)
	}

	return &event.CommandMonitor{
		Started: func(_ context.Context, evt *event.CommandStartedEvent) {
			collections.Store(evt.RequestID, collectionNameFromCommand(evt))
		},
		Succeeded: func(_ context.Context, evt *event.CommandSucceededEvent) {
			m.metrics.recordMongoOperation(evt.CommandName, take(evt.RequestID), evt.Duration, "success")
		},
		Failed: func(_ context.Context, evt *event.CommandFailedEvent) {
			m.metrics.recordMongoOperation(evt.CommandName, take(evt.RequestID), evt.Duration, "error")
		},
	}
}

func collectionNameFromCommand(evt *event.CommandStartedEvent) string {
	value, err := evt.Command.LookupErr(evt.CommandName)
	if err != nil {
		return "unknown"
	}

	name, ok := value.StringValueOK()
	if !ok {
		return "unknown"
	}

	return name
}
