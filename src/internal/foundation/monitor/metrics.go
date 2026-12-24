package monitor

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type EntityCounter func(ctx context.Context) (int64, error)

type Metrics struct {
	meter metric.Meter

	mongoOperationDuration metric.Float64Histogram
	snapshotIngested       metric.Int64Counter
	trackedEntities        metric.Int64ObservableGauge
}

func NewMetrics() *Metrics {
	meter := otel.Meter("hazelmere-api")

	mongoOperationDuration, _ := meter.Float64Histogram(
		"hazelmere.mongo.operation.duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of a MongoDB command issued by the API."),
	)

	snapshotIngested, _ := meter.Int64Counter(
		"hazelmere.snapshot.ingested",
		metric.WithDescription("Count of hiscore snapshots successfully persisted, labelled by kind."),
	)

	trackedEntities, _ := meter.Int64ObservableGauge(
		"hazelmere.tracked_entities",
		metric.WithDescription("Count of users with tracking enabled, labelled by kind."),
	)

	return &Metrics{
		meter:                  meter,
		mongoOperationDuration: mongoOperationDuration,
		snapshotIngested:       snapshotIngested,
		trackedEntities:        trackedEntities,
	}
}

func (m *Metrics) RecordSnapshotIngested(ctx context.Context, kind string) {
	m.snapshotIngested.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", kind)))
}

func (m *Metrics) RegisterTrackedEntityGauge(kind string, counter EntityCounter) {
	_, _ = m.meter.RegisterCallback(func(ctx context.Context, observer metric.Observer) error {
		count, err := counter(ctx)
		if err != nil {
			return nil
		}
		observer.ObserveInt64(m.trackedEntities, count, metric.WithAttributes(attribute.String("kind", kind)))
		return nil
	}, m.trackedEntities)
}

func (m *Metrics) recordMongoOperation(operation string, collection string, duration time.Duration, outcome string) {
	attrs := metric.WithAttributes(
		attribute.String("db.operation.name", operation),
		attribute.String("db.collection.name", collection),
		attribute.String("outcome", outcome),
	)
	m.mongoOperationDuration.Record(context.Background(), float64(duration.Milliseconds()), attrs)
}
