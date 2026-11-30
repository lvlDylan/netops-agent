# NetOps Agent

Agent léger écrit en Go permettant de collecter les métriques système (CPU, mémoire, disques, uptime) et de les transmettre en temps réel via WebSocket à l'API **NetOps**.

---

## Prérequis

- **Go 1.22+** (pour la compilation)
- Une instance **NetOps API** accessible (en local, réseau privé ou VPN)
- Le jeton d'authentification partagé avec l'API

---

## Paramètres & Configuration

L'agent se configure via des **variables d'environnement** (ou des flags CLI selon ton `main.go`) :

| Variable | Obligatoire | Exemple | Description |
| :--- | :---: | :--- | :--- |
| `NETOPS_WS_URL` *(ou `API_URL`)* | **Oui** | `ws://127.0.0.1:8080/ws/agent` | URL WebSocket de l'endpoint agent de l'API |
| `NETOPS_AUTH_TOKEN` *(ou `AUTH_TOKEN`)* | **Oui** | `mon_token_secret` | Jeton envoyé dans l'en-tête `X-Netops-Authorization` |
| `LOG_LEVEL` | Non | `info` | Niveau de logs (`debug`, `info`, `error`) |

> **Identifiant unique (`device_id`) :** Au premier lancement, l'agent génère et sauvegarde automatiquement son UUID localement (via le package `identity`) afin d'être reconnu de manière persistante par l'API.

---

## Compilation & Lancement

### 1. Compilation du binaire

```bash
# Linux / macOS
go build -o netops-agent ./cmd/agent

# Windows
go build -o netops-agent.exe ./cmd/agent
```

### 2. Lancement rapide

**Sous Linux / macOS :**
```bash
export NETOPS_WS_URL="ws://localhost:8080/ws/agent"
export NETOPS_AUTH_TOKEN="votre_token_secret"
./netops-agent
```

**Sous Windows (PowerShell) :**
```powershell
$env:NETOPS_WS_URL="ws://localhost:8080/ws/agent"
$env:NETOPS_AUTH_TOKEN="votre_token_secret"
.\netops-agent.exe
```

---

## Déploiement en service (Linux `systemd`)

Pour exécuter l'agent en arrière-plan au démarrage du serveur (`/etc/systemd/system/netops-agent.service`) :

```ini
[Unit]
Description=NetOps Monitoring Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/netops-agent
Environment="NETOPS_WS_URL=ws://127.0.0.1:8080/ws/agent"
Environment="NETOPS_AUTH_TOKEN=votre_token_secret"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Activation du service :
```bash
sudo systemctl daemon-reload
sudo systemctl enable --now netops-agent
sudo journalctl -u netops-agent -f
```