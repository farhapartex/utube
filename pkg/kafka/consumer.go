package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const leaveGroupTimeout = 10 * time.Second

type Message struct {
	Topic     string
	Partition int32
	Offset    int64
	Key       []byte
	Value     []byte
}

// MessageHandler processes one message; a returned error is logged and the message is not retried yet.
type MessageHandler func(ctx context.Context, msg Message) error

type ConsumerConfig struct {
	Config
	Group  string
	Topics []string
}

// Consumer reads a topic set as part of a consumer group and commits offsets only after messages are handled,
// which gives at-least-once delivery.
type Consumer struct {
	client  *kgo.Client
	handler MessageHandler
	log     *slog.Logger
}

func NewConsumer(ctx context.Context, cfg ConsumerConfig, handler MessageHandler, log *slog.Logger) (*Consumer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	if cfg.Group == "" || len(cfg.Topics) == 0 {
		return nil, errors.New("kafka: consumer group and topics are required")
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(cfg.ClientID),
		kgo.ConsumerGroup(cfg.Group),
		kgo.ConsumeTopics(cfg.Topics...),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("kafka: consumer client: %w", err)
	}

	if err := client.Ping(ctx); err != nil {
		client.Close()
		return nil, fmt.Errorf("kafka: consumer ping: %w", err)
	}

	return &Consumer{
		client:  client,
		handler: handler,
		log:     log.With("component", "kafka-consumer", "group", cfg.Group),
	}, nil
}

// Run polls until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) error {
	c.log.Info("consumer started")

	for {
		fetches := c.client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			c.log.Info("consumer stopped")
			return nil
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.log.Error("fetch failed", "topic", topic, "partition", partition, "error", err)
		})

		c.processBatch(ctx, fetches)

		// a batch interrupted by shutdown is left uncommitted so it is redelivered, never lost
		if ctx.Err() != nil {
			c.log.Info("consumer stopped, uncommitted batch will be redelivered")
			return nil
		}

		if err := c.client.CommitUncommittedOffsets(ctx); err != nil && ctx.Err() == nil {
			c.log.Error("offset commit failed", "error", err)
		}

		// rebalances are held during processing so a partition never moves mid-batch
		c.client.AllowRebalance()
	}
}

// processBatch handles each partition in its own goroutine: records keep their order within a
// partition while partitions are processed in parallel.
func (c *Consumer) processBatch(ctx context.Context, fetches kgo.Fetches) {
	var wg sync.WaitGroup

	fetches.EachPartition(func(p kgo.FetchTopicPartition) {
		if len(p.Records) == 0 {
			return
		}
		wg.Go(func() {
			for _, r := range p.Records {
				if ctx.Err() != nil {
					return
				}
				msg := Message{Topic: r.Topic, Partition: r.Partition, Offset: r.Offset, Key: r.Key, Value: r.Value}
				if err := c.handler(ctx, msg); err != nil {
					c.log.Error("message handling failed", "topic", r.Topic, "partition", r.Partition, "offset", r.Offset, "error", err)
				}
			}
		})
	})

	wg.Wait()
}

func (c *Consumer) Ping(ctx context.Context) error {
	return c.client.Ping(ctx)
}

// Close leaves the consumer group so partitions move to other members immediately instead of
// after the session timeout. The rebalance block from polling must be released first or leaving hangs.
func (c *Consumer) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), leaveGroupTimeout)
	defer cancel()

	c.client.AllowRebalance()
	err := c.client.LeaveGroupContext(ctx)
	c.client.CloseAllowingRebalance()

	if err != nil {
		return fmt.Errorf("kafka: leave group: %w", err)
	}
	return nil
}
