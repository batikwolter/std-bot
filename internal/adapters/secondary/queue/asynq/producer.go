package asynq

import (
	"context"
	"encoding/json"

	"github.com/hibiken/asynq"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

// Producer implements core JobQueue with asynq client.
type Producer struct {
	client    *asynq.Client
	queueName string
}

func NewProducer(redisOpt asynq.RedisClientOpt, queueName string) *Producer {
	if queueName == "" {
		queueName = DefaultQueueName
	}
	return &Producer{client: asynq.NewClient(redisOpt), queueName: queueName}
}

func (p *Producer) EnqueueInboundEvent(ctx context.Context, evt event.InboundEvent) error {
	payload, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	task := asynq.NewTask(TaskProcessInboundEvent, payload)
	_, err = p.client.EnqueueContext(ctx, task, asynq.Queue(p.queueName))
	return err
}

func (p *Producer) Close() error {
	return p.client.Close()
}
