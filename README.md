# WhatsSend

> Lightweight self-hosted WhatsApp messaging for Home Assistant and automation.

WhatsSend is a lightweight REST API that allows Home Assistant, scripts and other automation platforms to send WhatsApp messages using your own WhatsApp account.

Unlike cloud services or paid APIs, WhatsSend runs entirely on your own hardware, giving you full control over your data while keeping resource usage extremely low.

---

## Why WhatsSend?

- 📱 Uses your own WhatsApp account
- 🏠 Designed for Home Assistant
- 🐳 Docker ready
- ⚡ Lightweight and fast
- 🔒 Self-hosted
- 🌐 Simple REST API
- 🍓 Optimized for Raspberry Pi

---

## Features

- Send WhatsApp messages through a simple REST API
- Native Home Assistant integration
- Lightweight web interface
- Persistent WhatsApp session
- Docker support
- Configuration file
- Very low CPU and memory usage

---

## Quick Start

Clone the repository:

    git clone git@github.com:lbarreiro/whatssend.git
    cd whatssend

Build:

    go build -o whatssend ./cmd/whatssend

Run:

    ./whatssend

Docker image coming soon.

---

## Home Assistant

Example REST command:

    rest_command:
      whatssend:
        url: http://whatssend:8082/api/send
        method: POST
        content_type: application/json
        payload: >
          {
            "to": "{{ to }}",
            "message": "{{ message }}"
          }

---

## REST API

### POST /api/send

Example request:

    {
      "to": "351912345678",
      "message": "Hello from WhatsSend!"
    }

---

## Roadmap

- Docker Hub image
- Multi-session support
- Attachments
- Authentication
- Message templates
- Contacts
- Group messaging

---

## Contributing

Contributions, ideas and bug reports are always welcome.

---

## License

MIT License

