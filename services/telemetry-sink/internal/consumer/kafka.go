// Package consumer reads telemetry batches from Redpanda.
package consumer

import (
	"context"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
)

// Processor persists records and returns the subset safe to commit.
type Processor interface {
	Process(ctx context.Context, records []*kgo.Record) ([]*kgo.Record, error)
}

type recordClient interface {
	Poll(ctx context.Context) ([]*kgo.Record, error)
	Commit(ctx context.Context, records []*kgo.Record) error
	Ping(ctx context.Context) error
	Close()
}

// Consumer owns the Redpanda consumer-group loop.
type Consumer struct {
	client    recordClient
	processor Processor
	readiness *health.Readiness
	batchSize int
}

// New creates a manual-commit consumer. Offsets advance only after ClickHouse insertion.
func New(
	brokers []string,
	topic string,
	group string,
	batchSize int,
	flushInterval time.Duration,
	processor Processor,
	readiness *health.Readiness,
) (*Consumer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(topic),
		kgo.ConsumerGroup(group),
		kgo.DisableAutoCommit(),
		kgo.FetchMaxWait(flushInterval),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer: %w", err)
	}
	return &Consumer{
		client:    &kafkaRecordClient{client: client},
		processor: processor,
		readiness: readiness,
		batchSize: batchSize,
	}, nil
}

// Ping verifies that Redpanda is reachable.
func (c *Consumer) Ping(ctx context.Context) error {
	if err := c.client.Ping(ctx); err != nil {
		c.readiness.SetKafka(false)
		return err
	}
	c.readiness.SetKafka(true)
	return nil
}

// Run consumes until cancellation or a dependency failure.
func (c *Consumer) Run(ctx context.Context) error {
	for {
		records, err := c.client.Poll(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.readiness.SetKafka(false)
			return fmt.Errorf("poll Kafka: %w", err)
		}
		if len(records) == 0 {
			continue
		}
		for start := 0; start < len(records); start += c.batchSize {
			end := min(start+c.batchSize, len(records))
			committable, err := c.processor.Process(ctx, records[start:end])
			if err != nil {
				return err
			}
			if len(committable) == 0 {
				continue
			}
			if err := c.client.Commit(ctx, committable); err != nil {
				c.readiness.SetKafka(false)
				return fmt.Errorf("commit Kafka offsets: %w", err)
			}
			c.readiness.SetKafka(true)
		}
	}
}

// Close leaves the consumer group and releases network resources.
func (c *Consumer) Close() {
	c.client.Close()
	c.readiness.SetKafka(false)
}

type kafkaRecordClient struct {
	client *kgo.Client
}

func (c *kafkaRecordClient) Poll(ctx context.Context) ([]*kgo.Record, error) {
	fetches := c.client.PollFetches(ctx)
	if err := fetches.Err(); err != nil {
		return nil, err
	}
	return fetches.Records(), nil
}

func (c *kafkaRecordClient) Commit(ctx context.Context, records []*kgo.Record) error {
	return c.client.CommitRecords(ctx, records...)
}

func (c *kafkaRecordClient) Ping(ctx context.Context) error {
	return c.client.Ping(ctx)
}

func (c *kafkaRecordClient) Close() {
	c.client.Close()
}
