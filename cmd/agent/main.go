package main

import (
	"flag"
	"netops-agent/internal/collector"
	"netops-agent/internal/identity"
	"netops-agent/internal/logging"
	"netops-agent/internal/sender"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const AgentVersion = "0.1.2-ALPHA"

func main() {
	apiURL := flag.String("api", "ws://localhost:8080", "URL racine de l'API")
	authToken := flag.String("auth", "", "Authentication token")
	verbose := flag.Bool("v", false, "Activer les logs debugs")
	logFile := flag.Bool("log-file", true, "Activer la sortie de log sur le fichier log temporaire")
	flag.Parse()

	logger, err := logging.NewLogger(*verbose, *logFile)
	if err != nil {
		panic(err)
	}
	defer logger.Close()

	logger.Info("démarrage de NetOps Agent v%s", AgentVersion)
	deviceID, err := identity.GetDeviceID()
	if err != nil {
		logger.Error("échec lors de la récupération du device-id: %w", err)
	}
	logger.Info("machine identifiée: %s", deviceID)

	col, err := collector.NewCollector(deviceID, AgentVersion)
	if err != nil {
		logger.Error("échec de l'initialisation du collecteur: %v", err)
	}

	s := sender.New(*apiURL, deviceID, *authToken, col.Identity())
	defer func() {
		logger.Info("fermeture du websocket")
		_ = s.Close()
	}()

	runJob(col, s, logger)

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:

			runJob(col, s, logger)
		case <-quit:
			return
		}
	}
}

func runJob(col *collector.Collector, s *sender.Sender, log *logging.Logger) {
	log.Debug("début de la collecte des métriques...")

	payload, err := col.Collect()
	if err != nil {
		log.Error("erreur lors de la collecte système: %v", err)
		return
	}

	if err := s.SendHeartbeat(payload); err != nil {
		log.Error("échec d'envoie heartbeat: %v", err)
		return
	}

	log.Info("report transmis avec succès à l'API. (CPU: %.2f%%, RAM: %.2f%%)", payload.Metrics.CPU.UsagePercent, payload.Metrics.Memory.UsagePercent)
}
