package whatsapp

import (
	"context"
	"fmt"
	"log"
	"sync"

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
	client    *whatsmeow.Client
	container *sqlstore.Container
	mu        sync.Mutex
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

	c := &Client{
		client:    whatsmeow.NewClient(device, nil),
		container: container,
	}

	c.addEventHandlers()

	return c, nil
}

func (c *Client) addEventHandlers() {
	waClient := c.client

	waClient.AddEventHandler(func(evt any) {
		switch evt.(type) {

		case *events.Connected:
			log.Println("WhatsApp connected")
			CurrentState.Connected = true
			CurrentState.QR = ""
			if waClient.Store.ID != nil {
				CurrentState.Phone = waClient.Store.ID.User
			}

		case *events.Disconnected:
			log.Println("WhatsApp disconnected")
			CurrentState.Connected = false

		case *events.LoggedOut:
			log.Println("WhatsApp session logged out")
			CurrentState.Connected = false
			CurrentState.Phone = ""
			CurrentState.QR = ""
		}
	})
}

func (c *Client) connectLocked() error {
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

func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.connectLocked()
}

// ResetSession removes the current local WhatsApp session and starts a new pairing flow.
// It deliberately creates a new whatsmeow client after deleting the old device store so
// re-pairing is safe even after a server-side logout.
func (c *Client) ResetSession() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.client.Disconnect()

	if c.client.Store.ID != nil {
		if err := c.client.Store.Delete(context.Background()); err != nil {
			return err
		}
	}

	device, err := c.container.GetFirstDevice(context.Background())
	if err != nil {
		return err
	}

	c.client = whatsmeow.NewClient(device, nil)
	c.addEventHandlers()

	CurrentState.Connected = false
	CurrentState.Phone = ""
	CurrentState.QR = ""

	return c.connectLocked()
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
