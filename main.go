package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"

	"hsl-rt-feed-collector/internal/hfp"
)

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	broker, err := url.Parse(env("BROKER_URL", "mqtts://mqtt.hsl.fi:8883"))
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Broker: %s", broker.String())

	topic := env("TOPIC", "/hfp/v2/journey/#")
	clientID := env("CLIENT_ID", fmt.Sprintf("phuongnhhslrt%08x", rand.Uint32()))
	log.Printf("Broker: %s, Topic: %s, ClientID: %s", broker.String(), topic, clientID)

	config := autopaho.ClientConfig{
		ServerUrls: []*url.URL{broker},
		KeepAlive:  30,
		OnConnectionUp: func(cm *autopaho.ConnectionManager, ack *paho.Connack) {
			log.Println("Connected to broker")
			_, err := cm.Subscribe(ctx, &paho.Subscribe{
				Subscriptions: []paho.SubscribeOptions{
					{
						Topic: topic,
						QoS:   0,
					},
				},
			})
			if err != nil {
				log.Printf("Error subscribing to topic: %v", err)
			}
		},
		OnConnectError: func(err error) {
			log.Printf("Connection error: %v", err)
		},
		ClientID: clientID,
		OnPublishReceived: []func(paho.PublishReceived) (bool, error){
			func(msg paho.PublishReceived) (bool, error) {
				eventType, event, err := hfp.Decode(msg.Packet.Payload)
				if err != nil {
					log.Printf("%v (topic %s)", err, msg.Packet.Topic)
					return true, nil
				}

				switch eventType {
				case hfp.VehiclePosition:
					if event.Speed != nil {
						fmt.Printf("position: line %s, vehicle %d, %.1f m/s\n",
							event.Designation, event.Vehicle, *event.Speed)
					}
				case hfp.DoorsOpened:
					fmt.Printf("doors opened: line %s, vehicle %d\n",
						event.Designation, event.Vehicle)
				}
				return true, nil
			},
		},
		OnConnectionDown: func() bool {
			log.Printf("Connection down, attempting to reconnect...")
			return true
		},
	}

	cm, err := autopaho.NewConnection(ctx, config)
	if err != nil {
		log.Fatal(err)
	}

	<-ctx.Done()
	log.Println("Shutting down request received")

	<-cm.Done()
}
