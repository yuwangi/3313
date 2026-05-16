package mqtt

import (
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	mqtt.Client
	Broker   string
	OnMessage func(topic string, payload []byte)
}

func NewClient(broker string, clientID string, onMsg func(string, []byte)) *Client {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(clientID)
	opts.SetKeepAlive(2 * time.Second)
	opts.SetPingTimeout(1 * time.Second)

	opts.OnConnect = func(c mqtt.Client) {
		fmt.Printf("Connected to %s\n", broker)
	}
	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		fmt.Printf("Connection lost: %v\n", err)
	}

	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		if onMsg != nil {
			onMsg(msg.Topic(), msg.Payload())
		}
	})

	return &Client{
		Client:   mqtt.NewClient(opts),
		Broker:   broker,
		OnMessage: onMsg,
	}
}

func (c *Client) Connect() error {
	token := c.Client.Connect()
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

func (c *Client) Subscribe(topic string) error {
	token := c.Client.Subscribe(topic, 1, nil)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

func (c *Client) Unsubscribe(topic string) error {
	token := c.Client.Unsubscribe(topic)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

func (c *Client) Publish(topic string, message string) error {
	token := c.Client.Publish(topic, 1, false, message)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}
