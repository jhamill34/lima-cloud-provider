package main

import (
	"fmt"
	"lima-cloud-provider/internal/cas"
	"lima-cloud-provider/internal/command"
	"lima-cloud-provider/internal/config"
	"lima-cloud-provider/internal/lima"
	pb "lima-cloud-provider/pkg/k8s"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func loadConfig() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration. %v", err)
	}

	return cfg
}

func createListner(port int) net.Listener {
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	lis, err := net.Listen("tcp", addr)

	if err != nil {
		log.Fatalf("failed to listen to port %s. %v", addr, err)
	}

	return lis
}

func createCasServer(limaControl *lima.LimaControl) *grpc.Server {
	s := grpc.NewServer()
	reflection.Register(s)
	pb.RegisterCloudProviderServer(s, cas.NewCasServer(limaControl))

	return s
}

func startServer(server *grpc.Server, listener net.Listener) {
	// graceful shutdown
	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("Shutting down...")
	server.GracefulStop()
}

func main() {
	cfg := loadConfig()

	limaApi := command.NewLimaAPIFromConfig(&cfg.Lima)
	ansibleApi := command.NewAnsibleAPIFromConfig(&cfg.Ansible)

	limaControl := lima.NewLimaControl(limaApi, ansibleApi, cfg.Lima.AvailablePools)

	lis := createListner(cfg.Server.Port)
	server := createCasServer(limaControl)

	log.Printf("Lima Provider Service listening on %d", cfg.Server.Port)
	startServer(server, lis)
}
