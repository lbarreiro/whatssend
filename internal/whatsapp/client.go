package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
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

const sessionDBPath = "data/session.db"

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
		_ = container.Close()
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
// If the SQLite database itself is corrupted, the database files are removed and a
// completely new whatsmeow store is created before starting the pairing flow.
func (c *Client) ResetSession() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.client.Disconnect()

	// First try the normal whatsmeow device deletion path.
	if c.client.Store.ID != nil {
		if err := c.client.Store.Delete(context.Background()); err != nil {
			log.Printf("Failed to delete WhatsApp device from store: %v; recreating database", err)
		}
	}

	// Close the existing database before removing it. This also handles corrupted
	// SQLite databases, where Store.Delete() can fail with "database disk image is malformed".
	if err := c.container.Close(); err != nil {
		return fmt.Errorf("failed to close WhatsApp session database: %w", err)
	}

	for _, path := range []string{
		sessionDBPath,
		sessionDBPath + "-wal",
		sessionDBPath + "-shm",
	} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to remove WhatsApp session file %s: %w", path, err)
		}
	}

	container, err := sqlstore.New(
		context.Background(),
		"sqlite",
		sessionDB,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to create new WhatsApp session database: %w", err)
	}

	device, err := container.GetFirstDevice(context.Background())
	if err != nil {
		_ = container.Close()
		return err
	}

	c.container = container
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
