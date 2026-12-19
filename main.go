package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"log"
	"net"

	pb "Pinfildi_exercise_go/proto"

	"google.golang.org/grpc"
)

type Config struct {
	Addr     string
	Peers    []string
	N        int
	T        int
	Strategy string
	Word     string
	Timeout  int
	StartAt  int64
	Metrics  bool
}

func leggiConfig() Config {
	addr := flag.String("addr", "localhost:50051", "Indirizzo su cui questo nodo ascolta")
	peersStr := flag.String("peers", "", "Lista degli indirizzi dei peer separati da virgola")
	n := flag.Int("n", 0, "Numero totale di nodi N nella rete")
	t := flag.Int("t", 200, "Periodo T tra un round di gossip e il successivo (in ms)")
	strategy := flag.String("strategy", "push", "Strategia anti-entropy: push, pull, push-pull")
	word := flag.String("word", "", "Parola iniziale (vuota se il nodo non la conosce)")
	timeout := flag.Int("timeout", 500, "Timeout di ogni chiamata RPC")
	startAt := flag.Int64("start-at", 0, "Timestamp Unix in ms a cui iniziare il gossip (0 = subito)")
	metrics := flag.Bool("metrics", false, "Stampa righe strutturate per raccogliere le metriche")

	flag.Parse()

	// Validazione della strategia scelta (in Go lo switch non richiede break)
	switch *strategy {
	case "push", "pull", "push-pull":
		// strategia valida
	default:
		fmt.Fprintf(os.Stderr, "Errore: strategia %q non valida (usa push, pull o push-pull)\n", *strategy)
		os.Exit(1)
	}

	var peers []string
	if *peersStr != "" {
		for _, p := range strings.Split(*peersStr, ",") {
			p = strings.TrimSpace(p)
			if p != "" && p != *addr {
				peers = append(peers, p)
			}
		}
	}

	totalN := *n
	if totalN <= 0 {
		totalN = len(peers) + 1
	}

	return Config{
		Addr:     *addr,
		Peers:    peers,
		N:        totalN,
		T:        *t,
		Strategy: *strategy,
		Word:     *word,
		Timeout:  *timeout,
		StartAt:  *startAt,
		Metrics:  *metrics,
	}
}

func main() {
	cfg := leggiConfig()

	// Apriamo la porta TCP su cui ascolterà il server gRPC
	lis, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		log.Fatalf("[%s] Impossibile ascoltare sulla porta: %v", cfg.Addr, err)
	}

	// Creiamo lo stato del nodo e registriamo il servizio Gossip sul server gRPC
	nodo := NuovoNodo(cfg.Addr, cfg.Word, cfg.Metrics)
	grpcServer := grpc.NewServer()
	pb.RegisterGossipServer(grpcServer, nodo)

	fmt.Printf("[%s] Server gRPC in ascolto | strategia=%s | N=%d | T=%dms | peer=%v\n",
		cfg.Addr, cfg.Strategy, cfg.N, cfg.T, cfg.Peers)

	go nodo.avviaGossip(cfg)

	// Avviamo il server (rimane in ascolto finché non lo fermi con Ctrl+C)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("[%s] Errore del server gRPC: %v", cfg.Addr, err)
	}
}
