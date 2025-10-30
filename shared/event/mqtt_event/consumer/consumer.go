package consumer

import (
	"encoding/json"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/go-playground/validator/v10"
	"log"
	"test_TJ/shared/core/model"
	"test_TJ/shared/core/service/location_service"
	"test_TJ/shared/util"
)

type Consumer struct {
	config   *util.Config
	client   mqtt.Client
	svc      location_service.ILocationService
	validate *validator.Validate
}

func NewConsumer(svc location_service.ILocationService, config *util.Config) *Consumer {
	c := config.MQTT

	opts := mqtt.NewClientOptions().
		AddBroker(c.Broker).
		SetClientID(c.ConsumerClientID)

	if c.Username != "" {
		opts.SetUsername(c.Username)
		opts.SetPassword(c.Password)
	}

	client := mqtt.NewClient(opts)
	return &Consumer{config: config, client: client, svc: svc, validate: validator.New()}
}

func (s *Consumer) ConnectAndConsume(topic string) {
	if token := s.client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("MQTT connection error:", token.Error())
	}

	log.Println("Connected to MQTT broker, subscribing to:", topic)

	if token := s.client.Subscribe(topic, 1, s.handlerCreateLocation); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	select {}
}

func (s *Consumer) handlerCreateLocation(client mqtt.Client, msg mqtt.Message) {

	var request model.CreateVehicleLocationRequest
	if err := json.Unmarshal(msg.Payload(), &request); err != nil {
		log.Println("Invalid payload:", err)
		return
	}

	//validate request
	err := s.validate.Struct(request)
	if err != nil {
		log.Println("Invalid payload:", err)
		return
	}

	log.Println("MQTT Message Received :", string(msg.Payload()))

	if err := s.svc.CreateVehicleLocation(request); err != nil {
		log.Println("Failed to save:", err)
	}
}
