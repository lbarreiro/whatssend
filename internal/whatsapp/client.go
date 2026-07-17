package whatsapp

import (
	"context"
	"fmt"
	"log"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	_ "modernc.org/sqlite"
)

const sessionDB = "file:data/session.db?_pragma=foreign_keys(1)"

type Client struct {
	client *whatsmeow.Client
}

func New() (*Client, error) {
	ctx := context.Background()

	container, err := sqlstore.New(
		ctx,
		"sqlite",
		sessionDB,
		nil,
	)
	if err != nil {
		return nil, err
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}

	c := whatsmeow.NewClient(device, nil)

	c.AddEventHandler(func(evt any) {
		switch evt.(type) {

		case *events.Connected:
			log.Println("WhatsApp connected")
			CurrentState.Connected = true
			CurrentState.QR = ""
			if c.Store.ID != nil {
				CurrentState.Phone = c.Store.ID.User
			}

		case *events.Disconnected:
			log.Println("WhatsApp disconnected")
			CurrentState.Connected = false
		}
	})

	return &Client{
		client: c,
	}, nil
}

func (c *Client) Connect() error {
	if c.client.Store.ID == nil {
		qrChan, err := c.client.GetQRChannel(context.Background())
		if err != nil {
			return err
		}

		go func() {
			for evt := range qrChan {
				CurrentState.QR = evt.Code
				fmt.Printf("QR EVENT: %s\n", evt.Event)
			}
		}()
	}

	return c.client.Connect()
}

func (c *Client) SendText(to, text string) error {
	log.Printf("Sending WhatsApp to %s", to)

	jid := types.NewJID(to, types.DefaultUserServer)

	resp, err := c.client.SendMessage(
		context.Background(),
		jid,
		&waE2E.Message{
			Conversation: proto.String(text),
		},
	)

	if err != nil {
		log.Printf("Failed to send to %s: %v", to, err)
		return err
	}

	log.Printf("Message sent to %s (id=%s)", to, resp.ID)

	return nil
}
