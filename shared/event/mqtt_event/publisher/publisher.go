package publisher

import (
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"log"
	"test_TJ/shared/util"
)

type Publisher struct {
	config *util.Config
	client mqtt.Client
}

func NewPublisher(config *util.Config) *Publisher {
	c := config.MQTT

	opts := mqtt.NewClientOptions().
		AddBroker(c.Broker).
		SetClientID(c.PublisherClientID)

	if c.Username != "" {
		opts.SetUsername(c.Username)
		opts.SetPassword(c.Password)
	}

	client := mqtt.NewClient(opts)
	return &Publisher{config: config, client: client}
}

func (p *Publisher) Publish(message, topic string) {
	if token := p.client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("MQTT connection error:", token.Error())
	}

	pub := p.client.Publish(topic, 1, false, message)
	pub.Wait()
	if pub.Error() != nil {
		log.Printf("[MQTT] ❌ Publish failed: %v\n", pub.Error())
	} else {
		log.Printf("[MQTT] ✅ Published: %s Topic: %s\n", message, topic)
	}
	//select {}
}

func (p *Publisher) Close() {
	p.client.Disconnect(250)
	log.Println("[MQTT] ❌ Disconnected")
}
