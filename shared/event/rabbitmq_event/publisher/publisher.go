package publisher

import (
	"encoding/json"
	"fmt"
	amqp "github.com/rabbitmq/amqp091-go"
	"log"
	"test_TJ/shared/util"
)

type Publisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  *util.Config
}

func NewPublisher(config *util.Config) *Publisher {
	cfg := config.RabbitMQ
	fmt.Println("test", cfg.URI)
	conn, err := amqp.Dial(cfg.URI)
	if err != nil {
		log.Fatalf("RabbitMQ connection failed: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("RabbitMQ open channel failed: %v", err)
	}

	return &Publisher{
		conn:    conn,
		channel: ch,
		config:  config,
	}
}

func (p *Publisher) SetupPublisher(exchange, topic string) error {
	err := p.channel.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	_, err = p.channel.QueueDeclare(
		topic,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = p.channel.QueueBind(
		topic,
		topic,
		exchange,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	log.Println("✅ RabbitMQ setup completed")
	return nil
}

func (p *Publisher) Publish(data interface{}, topic, exchange string) error {
	msg, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return p.channel.Publish(
		exchange,
		topic,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         msg,
			DeliveryMode: amqp.Persistent,
		},
	)
}
