package main

import (
	"context"
	"log"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"

	"hsl-rt-feed-collector/internal/recorder"
)

const (
	keepAliveSeconds = 30
	retryDelay       = 2 * time.Second
)

func connect(ctx context.Context, cfg config, rec *recorder.Recorder) (*autopaho.ConnectionManager, error) {
	var connections atomic.Int64

	subscribe := func(cm *autopaho.ConnectionManager, connection int64) {
		for ctx.Err() == nil && connections.Load() == connection {
			_, err := cm.Subscribe(ctx, &paho.Subscribe{
				Subscriptions: []paho.SubscribeOptions{{Topic: cfg.topic, QoS: 0}},
			})
			if err == nil {
				log.Printf("Subscribed (connection %d)", connection)
				return
			}
			log.Printf("Subscribe failed (connection %d): %v", connection, err)
			time.Sleep(retryDelay)
		}
	}

	return autopaho.NewConnection(ctx, autopaho.ClientConfig{
		ServerUrls:       []*url.URL{cfg.broker},
		ClientID:         cfg.clientID,
		KeepAlive:        keepAliveSeconds,
		ReconnectBackoff: autopaho.NewConstantBackoff(retryDelay),
		OnConnectionUp: func(cm *autopaho.ConnectionManager, _ *paho.Connack) {
			connection := connections.Add(1)
			log.Printf("Connected (connection %d)", connection)
			// autopaho requires this callback not to block.
			go subscribe(cm, connection)
		},
		OnConnectionDown: func() bool {
			log.Print("Disconnected, reconnecting")
			return true
		},
		OnConnectError: func(err error) {
			log.Printf("Connection attempt failed: %v", err)
		},
		OnClientError: func(err error) {
			log.Printf("Connection lost: %v", err)
		},
		OnServerDisconnect: func(d *paho.Disconnect) {
			log.Printf("Broker closed the connection: reason code %d", d.ReasonCode)
		},
		OnPublishReceived: []func(paho.PublishReceived) (bool, error){
			func(msg paho.PublishReceived) (bool, error) {
				rec.Push(recorder.Message{
					ReceivedAt: time.Now(),
					Topic:      msg.Packet.Topic,
					Payload:    msg.Packet.Payload,
				})
				return true, nil
			},
		},
	})
}
