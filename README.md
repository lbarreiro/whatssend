# WhatsSend

WhatsSend is a lightweight Go service that connects to WhatsApp using WhatsMeow and exposes a simple HTTP API for sending messages.

## Features

- WhatsApp Web connection (WhatsMeow)
- Persistent SQLite session
- QR Code pairing
- Automatic reconnection
- Simple web interface
- REST API
- Send text messages
- Docker support
- Lightweight and Raspberry Pi friendly

---

## API

### Send a message

**POST** `/api/send`

Request:

    {
      "to": "351XXXXXXXXX",
      "message": "Hello from WhatsSend!"
    }

Response:

    {
      "success": true
    }

---

## Development

Build and run:

    ./run.sh

---

## Docker

Build:

    docker compose build

Run:

    docker compose up

---

## Project Structure

    cmd/
    config/
    data/
    internal/
    web/

---

## Roadmap

- [x] WhatsApp connection
- [x] Persistent session
- [x] QR Code pairing
- [x] Web interface
- [x] REST API
- [x] Send text messages
- [x] Docker support
- [ ] Home Assistant integration
- [ ] Receive messages
- [ ] Images
- [ ] Documents
- [ ] Group messaging

---

## License

MIT
