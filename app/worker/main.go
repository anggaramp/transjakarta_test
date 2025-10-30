package main

import (
	"fmt"
	"log"
	"test_TJ/shared/event/mqtt_event/publisher"
	"test_TJ/shared/util"
	"time"
)

func main() {

	err, config := util.LoadConfig("../shared/config/env.yaml")

	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	mqttPublisher := publisher.NewPublisher(config)

	for {
		lat, lng := util.RandomJakartaLatLng()
		msg := fmt.Sprintf(`{"vehicle_id": "VEH1234", "latitude": %f, "longitude": %f, "timestamp": %d}`, lat, lng, time.Now().Unix())

		mqttPublisher.Publish(msg, "/fleet/vehicle/{vehicle_id}/location")
		time.Sleep(2 * time.Second)
	}

}
