package mq

import (
	"context"
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/steax/billing-wallet-service/internal/domain"
)

// Exchange — topic exchange событий Steax.
const Exchange = "steax.events"

// Consumer слушает события брокера с автоматическим переподключением.
type Consumer struct {
	url   string
	queue string
	keys  []string
}

func NewConsumer(url, queue string, keys ...string) *Consumer {
	return &Consumer{url: url, queue: queue, keys: keys}
}

// Run блокирующий цикл потребления: переподключение с задержкой 3s.
func (c *Consumer) Run(ctx context.Context, handle func(context.Context, domain.PurchaseEvent) error) error {
	for {
		if err := c.consumeOnce(ctx, handle); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("mq: consumer %s error: %v; retrying in 3s", c.queue, err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
		}
	}
}

func (c *Consumer) consumeOnce(ctx context.Context, handle func(context.Context, domain.PurchaseEvent) error) error {
	conn, err := amqp.Dial(c.url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	q, err := ch.QueueDeclare(c.queue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	for _, key := range c.keys {
		if err := ch.QueueBind(q.Name, key, Exchange, false, nil); err != nil {
			return err
		}
	}
	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}
	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m, ok := <-msgs:
			if !ok {
				return errChannelClosed
			}
			var ev domain.PurchaseEvent
			if err := json.Unmarshal(m.Body, &ev); err != nil {
				_ = m.Nack(false, false)
				continue
			}
			if err := handle(ctx, ev); err != nil {
				_ = m.Nack(false, true)
				continue
			}
			_ = m.Ack(false)
		}
	}
}

type mqError string

func (e mqError) Error() string { return string(e) }

const errChannelClosed = mqError("rabbitmq: channel closed")
