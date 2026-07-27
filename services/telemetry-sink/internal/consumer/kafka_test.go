package consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/yashsavle/fleet-os/services/telemetry-sink/internal/health"
)

type fakeRecordClient struct {
	polls      [][]*kgo.Record
	pollErr    error
	commitErr  error
	pingErr    error
	committed  []*kgo.Record
	closed     bool
	pollCalls  int
	cancelPoll context.CancelFunc
}

func (c *fakeRecordClient) Poll(ctx context.Context) ([]*kgo.Record, error) {
	if c.pollCalls < len(c.polls) {
		records := c.polls[c.pollCalls]
		c.pollCalls++
		return records, nil
	}
	if c.pollErr != nil {
		return nil, c.pollErr
	}
	if c.cancelPoll != nil {
		c.cancelPoll()
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

func (c *fakeRecordClient) Commit(_ context.Context, records []*kgo.Record) error {
	c.committed = append(c.committed, records...)
	return c.commitErr
}

func (c *fakeRecordClient) Ping(context.Context) error {
	return c.pingErr
}

func (c *fakeRecordClient) Close() {
	c.closed = true
}

type fakeProcessor struct {
	committable []*kgo.Record
	err         error
	calls       int
}

func (p *fakeProcessor) Process(
	_ context.Context,
	_ []*kgo.Record,
) ([]*kgo.Record, error) {
	p.calls++
	return p.committable, p.err
}

func testConsumer(client recordClient, processor Processor, readiness *health.Readiness) *Consumer {
	return &Consumer{client: client, processor: processor, readiness: readiness, batchSize: 2}
}

func TestRunProcessesAndCommitsThenStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	record := &kgo.Record{Offset: 1}
	client := &fakeRecordClient{polls: [][]*kgo.Record{{record}}, cancelPoll: cancel}
	processor := &fakeProcessor{committable: []*kgo.Record{record}}
	readiness := &health.Readiness{}
	readiness.SetClickHouse(true)
	consumer := testConsumer(client, processor, readiness)

	if err := consumer.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if processor.calls != 1 || len(client.committed) != 1 {
		t.Fatalf("calls=%d committed=%d", processor.calls, len(client.committed))
	}
	if !readiness.Ready() {
		t.Fatal("successful commit should leave Kafka ready")
	}
}

func TestRunReturnsPollProcessAndCommitErrors(t *testing.T) {
	wantErr := errors.New("unavailable")
	tests := []struct {
		name      string
		client    *fakeRecordClient
		processor *fakeProcessor
	}{
		{
			name:      "poll",
			client:    &fakeRecordClient{pollErr: wantErr},
			processor: &fakeProcessor{},
		},
		{
			name:      "process",
			client:    &fakeRecordClient{polls: [][]*kgo.Record{{{}}}},
			processor: &fakeProcessor{err: wantErr},
		},
		{
			name: "commit",
			client: &fakeRecordClient{
				polls:     [][]*kgo.Record{{{}}},
				commitErr: wantErr,
			},
			processor: &fakeProcessor{committable: []*kgo.Record{{}}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			readiness := &health.Readiness{}
			readiness.SetKafka(true)
			readiness.SetClickHouse(true)
			err := testConsumer(test.client, test.processor, readiness).Run(context.Background())
			if !errors.Is(err, wantErr) {
				t.Fatalf("Run() error = %v, want wrapped %v", err, wantErr)
			}
		})
	}
}

func TestRunSkipsEmptyPollAndEmptyCommit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &fakeRecordClient{polls: [][]*kgo.Record{nil, {{Offset: 1}}}, cancelPoll: cancel}
	processor := &fakeProcessor{}
	if err := testConsumer(client, processor, &health.Readiness{}).Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if processor.calls != 1 || len(client.committed) != 0 {
		t.Fatalf("calls=%d committed=%d", processor.calls, len(client.committed))
	}
}

func TestRunSplitsLargePollIntoConfiguredBatches(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	records := []*kgo.Record{{Offset: 1}, {Offset: 2}, {Offset: 3}}
	client := &fakeRecordClient{polls: [][]*kgo.Record{records}, cancelPoll: cancel}
	processor := &fakeProcessor{committable: records}
	consumer := testConsumer(client, processor, &health.Readiness{})

	if err := consumer.Run(ctx); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if processor.calls != 2 {
		t.Fatalf("processor calls = %d, want 2", processor.calls)
	}
}

func TestPingAndCloseUpdateReadiness(t *testing.T) {
	client := &fakeRecordClient{}
	readiness := &health.Readiness{}
	readiness.SetClickHouse(true)
	consumer := testConsumer(client, &fakeProcessor{}, readiness)
	if err := consumer.Ping(context.Background()); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
	if !readiness.Ready() {
		t.Fatal("successful ping should set Kafka ready")
	}
	consumer.Close()
	if readiness.Ready() || !client.closed {
		t.Fatalf("Close() readiness=%v closed=%v", readiness.Ready(), client.closed)
	}
}

func TestPingFailureClearsReadiness(t *testing.T) {
	wantErr := errors.New("unavailable")
	client := &fakeRecordClient{pingErr: wantErr}
	readiness := &health.Readiness{}
	readiness.SetKafka(true)
	readiness.SetClickHouse(true)
	if err := testConsumer(client, &fakeProcessor{}, readiness).Ping(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("Ping() error = %v", err)
	}
	if readiness.Ready() {
		t.Fatal("failed ping should clear Kafka readiness")
	}
}

func TestNewConsumerAndKafkaPingFailure(t *testing.T) {
	readiness := &health.Readiness{}
	consumer, err := New(
		[]string{"127.0.0.1:1"},
		"fleetos.telemetry.v1",
		"test-group",
		10,
		10*time.Millisecond,
		&fakeProcessor{},
		readiness,
	)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := consumer.Ping(ctx); err == nil {
		t.Fatal("Ping() error = nil, want unreachable broker")
	}
	consumer.Close()
}
