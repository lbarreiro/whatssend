# WhatsSend

A lightweight self-hosted WhatsApp REST API built with Go.

WhatsSend allows you to send WhatsApp messages through a simple REST API while keeping your own WhatsApp account and session under your control.

---

# Quick Start

Create a directory:

```bash
mkdir whatssend
cd whatssend
```

Create a file named `docker-compose.yml`:

```yaml
services:
  whatssend:
    image: lbarreiro71/whatssend:latest

    container_name: whatssend

    restart: unless-stopped

    ports:
      - "8082:8082"

    volumes:
      - ./data:/app/data

    environment:
      TZ: Europe/Lisbon
```

Start the container:

```bash
docker compose up -d
```

Open your browser:

```
http://YOUR_SERVER_IP:8082
```

Scan the QR Code once.

Done.

---

# REST API

Send a message:

```
POST /api/send
```

Example:

```json
{
    "to":"351912345678",
    "message":"Hello from WhatsSend!"
}
```

Example using curl:

```bash
curl -X POST http://localhost:8082/api/send \
-H "Content-Type: application/json" \
-d '{
  "to":"351912345678",
  "message":"Hello!"
}'
```

---

# Home Assistant

```yaml
rest_command:
  whatssend:
    url: "http://YOUR_SERVER_IP:8082/api/send"
    method: POST
    content_type: application/json
    payload: >
      {
        "to": {{ to | to_json }},
        "message": {{ message | to_json }}
      }
```

---

# Persistent Storage

WhatsSend stores all data in:

```
data/
├── config.yaml
└── session.db
```

Keep this folder to preserve your WhatsApp session.

---

# Features

- Lightweight
- Self-hosted
- QR authentication
- Persistent session
- REST API
- Docker
- Home Assistant integration

---

# Updates and maintenance

Docker images are available for Linux amd64 and arm64. The `latest` tag tracks the main branch; versioned tags are published for GitHub releases.

Every Monday at 04:23 UTC, GitHub Actions checks for Go dependency updates (including Whatsmeow), updates the module files, runs Go tests and, if dependencies changed, builds and publishes both Docker architectures. Validated dependency changes are committed back to main. The Dockerfile uses the versions recorded in go.mod and go.sum rather than independently selecting the latest library.

The Docker Publish workflow can also be started manually from the Actions tab. Pushes to main and version tags continue to trigger Docker builds. GitHub Releases and the manual Build Binaries workflow provide standalone binaries.

Maintenance results (success, failure or no changes) are sent to the maintainer's ntfy topic at https://ntfy.lbarreiro.net/diun. Notification delivery requires the endpoint to accept requests from GitHub Actions. Failed builds do not publish a new image. A successful build does not guarantee live WhatsApp pairing.

To update an existing Docker installation manually:

```bash
docker compose pull
docker compose up -d
```

Keep the persistent data directory. The workflow does not restart your local container.

# Troubleshooting

- If the session is disconnected, open the web interface and use **Apagar sessão e gerar novo QR** to reset the local session and pair again. This removes the existing local session.
- If no QR appears within 60 seconds, automatic page refresh stops and a warning is displayed.
- If logs show `err-client-outdated`, update to the latest successfully published Docker image. WhatsApp protocol changes may require additional code fixes.
- Inspect container logs with `docker compose logs --tail=100 whatssend`.
- Back up the data directory securely; it contains sensitive session credentials.
- Do not expose the API or session-reset interface directly to the public internet without access controls.

---

# Source Code

https://github.com/lbarreiro/whatssend

---

# License

MIT
