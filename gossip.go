package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	pb "Pinfildi_exercise_go/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func (n *Nodo) avviaGossip(cfg Config) {
	if len(cfg.Peers) == 0 {
		return
	}

	clients := make(map[string]pb.GossipClient)
	for _, peerAddr := range cfg.Peers {
		conn, err := grpc.NewClient(peerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			fmt.Printf("[%s] Errore creazione client verso %s: %v\n", n.addr, peerAddr, err)
			continue
		}
		defer conn.Close()
		clients[peerAddr] = pb.NewGossipClient(conn)
	}

	if cfg.StartAt > 0 {
		wait := time.Until(time.UnixMilli(cfg.StartAt))
		if wait > 0 {
			time.Sleep(wait)
		}
	}

	ticker := time.NewTicker(time.Duration(cfg.T) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		peerAddr := cfg.Peers[rand.Intn(len(cfg.Peers))]
		client, ok := clients[peerAddr]
		if !ok {
			continue
		}

		n.eseguiRound(cfg, peerAddr, client)
	}
}

func (n *Nodo) eseguiRound(cfg Config, peerAddr string, client pb.GossipClient) {
	myWord := n.getWord()

	switch cfg.Strategy {
	case "push":
		if myWord == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Millisecond)
		defer cancel()

		sentAt := time.Now().UnixMilli()
		_, err := client.Push(ctx, &pb.Rumor{Word: myWord, Sender: n.addr})
		if err == nil {
			n.incrementaRPC(sentAt)
		}

	case "pull":
		if myWord != "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Millisecond)
		defer cancel()

		sentAt := time.Now().UnixMilli()
		resp, err := client.Pull(ctx, &pb.PullRequest{})
		if err == nil {
			n.incrementaRPC(sentAt)
			n.imparaParola(resp.GetWord(), resp.GetSender())
		}

	case "push-pull":
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Millisecond)
		defer cancel()

		sentAt := time.Now().UnixMilli()
		resp, err := client.PushPull(ctx, &pb.Rumor{Word: myWord, Sender: n.addr})
		if err == nil {
			n.incrementaRPC(sentAt)
			n.imparaParola(resp.GetWord(), resp.GetSender())
		}
	}

}
