package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	pb "Pinfildi_exercise_go/proto"
)

type Nodo struct {
	pb.UnimplementedGossipServer

	mu          sync.Mutex
	addr        string
	word        string
	learned     bool
	learnedFrom string
	learnedAt   time.Time
	rpcSent     int
	metrics     bool
}

func NuovoNodo(addr string, initialWord string, metrics bool) *Nodo {
	n := &Nodo{
		addr:    addr,
		word:    initialWord,
		metrics: metrics,
	}

	if initialWord != "" {
		n.learned = true
		n.learnedFrom = "INIT"
		n.learnedAt = time.Now()

		fmt.Printf("[%s] Avviato con parola iniziale: %q\n", n.addr, n.word)
	}

	return n
}

func (n *Nodo) getWord() string {
	n.mu.Lock()
	defer n.mu.Unlock()

	return n.word
}

func (n *Nodo) imparaParola(word string, from string) bool {
	if word == "" {
		return false
	}

	n.mu.Lock()
	defer n.mu.Unlock()

	if n.learned {
		return false
	}

	n.word = word
	n.learned = true
	n.learnedFrom = from
	n.learnedAt = time.Now()

	fmt.Printf("[%s] IMPARATA parola %q da %s alle %s\n",
		n.addr, n.word, from, n.learnedAt.Format("15:04:05.000"))

	if n.metrics {
		fmt.Printf("METRIC|LEARNED|%s|%s|%d\n", n.addr, from, n.learnedAt.UnixMilli())
	}
	return true
}

// Push: un altro peer ci invia la sua parola (strategia Push).
func (n *Nodo) Push(ctx context.Context, req *pb.Rumor) (*pb.Ack, error) {
	n.imparaParola(req.GetWord(), req.GetSender())
	return &pb.Ack{}, nil
}

// Pull: un altro peer ci chiede se conosciamo la parola (strategia Pull).
func (n *Nodo) Pull(ctx context.Context, req *pb.PullRequest) (*pb.Rumor, error) {
	return &pb.Rumor{
		Word:   n.getWord(),
		Sender: n.addr,
	}, nil
}

// PushPull: scambio bidirezionale dello stato (strategia Push-Pull).
func (n *Nodo) PushPull(ctx context.Context, req *pb.Rumor) (*pb.Rumor, error) {
	// Salviamo il nostro stato prima di apprendere l'eventuale parola ricevuta
	myWord := n.getWord()
	n.imparaParola(req.GetWord(), req.GetSender())

	return &pb.Rumor{
		Word:   myWord,
		Sender: n.addr,
	}, nil
}

func (n *Nodo) incrementaRPC(sentAt int64) {
	n.mu.Lock()
	n.rpcSent++
	showMetrics := n.metrics
	n.mu.Unlock()

	if showMetrics {
		fmt.Printf("METRIC|RPC|%s|%d\n", n.addr, sentAt)
	}
}

func (n *Nodo) getRPCSent() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.rpcSent
}
