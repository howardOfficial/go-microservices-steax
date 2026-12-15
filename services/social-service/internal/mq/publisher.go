package mq

import (
	"context"
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/steax/social-service/internal/domain"
)

// Exchange — topic exchange событий Steax.
const Exchange = "steax.events"

// Publisher публикует события соцсети (заявки в друзья, баны).
type Publisher struct {
	url  string
	conn *amqp.Connection
	ch   *amqp.Channel
}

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

// FriendRequested публикует friend.requested (получателю — заявка в друзья).
func (p *Publisher) FriendRequested(ctx context.Context, fromUserID, toUserID string) error {
	return p.publish(ctx, "friend.requested", domain.SocialEvent{
		Type:         "FriendRequest",
		UserID:       fromUserID,
		TargetUserID: toUserID,
		TS:           time.Now().UTC(),
	})
}

// UserBanned публикует user.banned (уведомление о бане).
func (p *Publisher) UserBanned(ctx context.Context, userID, reason string) error {
	return p.publish(ctx, "user.banned", domain.SocialEvent{
		Type:         "UserBanned",
		TargetUserID: userID,
		Reason:       reason,
		TS:           time.Now().UTC(),
	})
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

func (p *Publisher) Close() {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		_ = p.conn.Close()
	}
}
