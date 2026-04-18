package asynq

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

// Consumer runs asynq worker and dispatches tasks to app ports.
type Consumer struct {
	server   *asynq.Server
	mux      *asynq.ServeMux
	ingestor ports.EventIngestor
	logger   ports.Logger
}

func NewConsumer(redisOpt asynq.RedisClientOpt, ingestor ports.EventIngestor, logger ports.Logger) *Consumer {
	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 10,
		Queues:      map[string]int{DefaultQueueName: 1},
	})
	mux := asynq.NewServeMux()
	c := &Consumer{server: srv, mux: mux, ingestor: ingestor, logger: logger}
	mux.HandleFunc(TaskProcessInboundEvent, c.handleInboundEvent)
	return c
}

func (c *Consumer) Start() error {
	return c.server.Start(c.mux)
}

func (c *Consumer) Shutdown() {
	c.server.Shutdown()
}

func (c *Consumer) handleInboundEvent(ctx context.Context, task *asynq.Task) error {
	var evt event.InboundEvent
	if err := json.Unmarshal(task.Payload(), &evt); err != nil {
		c.logger.Error("worker payload decode failed", err, nil)
		return err
	}
	if err := c.ingestor.Ingest(ctx, evt); err != nil {
		c.logger.Error("worker ingest failed", err, map[string]any{"event_id": evt.EventID})
		return err
	}
	c.logger.Info("worker handled inbound event", map[string]any{"event_id": evt.EventID})
	return nil
}
