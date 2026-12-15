package mq

import (
	"context"
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/steax/store-catalog-service/internal/domain"
)

// Exchange — topic exchange, на котором живут все события Steax.
const Exchange = "steax.events"

// Publisher публикует события каталога в RabbitMQ.
type Publisher struct {
	url  string
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewPublisher устанавливает соединение с ретраями и объявляет exchange.
func NewPublisher(url string) *Publisher {
	p := &Publisher{url: url}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		err := p.connect()
		if err == nil {
			return p
		}
		log.Printf("mq: rabbitmq unavailable, retrying: %v", err)
		time.Sleep(2 * time.Second)
	}
	log.Println("mq: proceeding without RabbitMQ connection (publishes will fail)")
	return p
}

func (p *Publisher) connect() error {
	conn, err := amqp.Dial(p.url)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	p.conn, p.ch = conn, ch
	return nil
}

// GameModerated реализует domain.Events: публикует game.moderated.
func (p *Publisher) GameModerated(ctx context.Context, ev domain.ModerationEvent) error {
	return p.publish(ctx, "game.moderated", ev)
}

func (p *Publisher) publish(ctx context.Context, routingKey string, payload interface{}) error {
	if p.ch == nil {
		return errNotConnected
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return p.ch.PublishWithContext(ctx, Exchange, routingKey, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
		Body:         body,
	})
}

type mqError string

func (e mqError) Error() string { return string(e) }

const errNotConnected = mqError("rabbitmq: not connected")

// Close освобождает соединение.
func (p *Publisher) Close() {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		_ = p.conn.Close()
	}
}
