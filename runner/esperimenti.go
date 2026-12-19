package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const tMs = 100 // periodo T tra un round e il successivo (ms)

func eseguiRun(strategia string, n, portaBase int) (round50, round100 float64, rpcs int, ok bool) {
	addrs := make([]string, n)
	for i := 0; i < n; i++ {
		addrs[i] = fmt.Sprintf("localhost:%d", portaBase+i)
	}
	peers := strings.Join(addrs, ",")
	startAt := time.Now().Add(time.Duration(800+n*40) * time.Millisecond).UnixMilli()

	var (
		mu      sync.Mutex
		learned = map[string]int64{addrs[0]: startAt} // il nodo 0 parte già informato
		rpcTs   []int64
		done    = make(chan struct{})
		wg      sync.WaitGroup
		cmds    []*exec.Cmd
	)

	// 1. Avvia gli N processi node.exe
	for i := 0; i < n; i++ {
		args := []string{
			"-addr", addrs[i], "-peers", peers,
			"-t", strconv.Itoa(tMs), "-strategy", strategia,
			"-start-at", strconv.FormatInt(startAt, 10), "-metrics",
		}
		if i == 0 {
			args = append(args, "-word", "segreto")
		}

		cmd := exec.Command("./node.exe", args...)
		cmd.Stderr = os.Stderr
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			continue
		}
		cmds = append(cmds, cmd)

		// Legge in parallelo i log METRIC del nodo
		wg.Add(1)
		go func() {
			defer wg.Done()
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				p := strings.Split(sc.Text(), "|")
				if len(p) == 5 && p[0] == "METRIC" && p[1] == "LEARNED" {
					ts, _ := strconv.ParseInt(p[4], 10, 64)
					mu.Lock()
					if _, esiste := learned[p[2]]; !esiste {
						learned[p[2]] = ts
						if len(learned) == n {
							select {
							case <-done:
							default:
								close(done)
							}
						}
					}
					mu.Unlock()
				} else if len(p) == 4 && p[0] == "METRIC" && p[1] == "RPC" {
					ts, _ := strconv.ParseInt(p[3], 10, 64)
					mu.Lock()
					rpcTs = append(rpcTs, ts)
					mu.Unlock()
				}
			}
			if err := sc.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "errore lettura stdout: %v\n", err)
			}
		}()
	}

	// 2. Aspetta la convergenza (max 30s) e poi chiude tutti i processi
	select {
	case <-done:
		time.Sleep(150 * time.Millisecond)
		ok = true
	case <-time.After(10 * time.Second):
	}
	for _, c := range cmds {
		_ = c.Process.Kill()
	}
	wg.Wait()
	for _, c := range cmds {
		_ = c.Wait()
	}
	if !ok {
		return 0, 0, 0, false
	}

	// 3. Calcola round al 50%, round al 100% e RPC totali fino alla convergenza
	var ts []int64
	for _, t := range learned {
		ts = append(ts, t)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })

	last := ts[n-1]
	round50 = float64(max(int64(0), ts[n/2-1]-startAt)) / float64(tMs)
	round100 = float64(max(int64(0), last-startAt)) / float64(tMs)
	for _, t := range rpcTs {
		if t <= last {
			rpcs++
		}
	}
	return round50, round100, rpcs, true
}

func main() {
	runs := flag.Int("runs", 10, "ripetizioni per configurazione")
	flag.Parse()

	f, err := os.Create("risultati.csv")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	fmt.Fprintln(f, "strategia,n,run,round_50,round_100,rpcs")

	porta := 20000
	fmt.Printf("%-10s | %2s | %8s | %9s | %9s\n", "Strategia", "N", "Round50%", "Round100%", "RPC medie")
	fmt.Println(strings.Repeat("-", 50))

	for _, strategia := range []string{"push", "pull", "push-pull"} {
		for _, n := range []int{8, 16, 32} {
			var sum50, sum100, sumRPC float64
			validi := 0
			for r := 1; r <= *runs; r++ {
				r50, r100, rpcs, ok := eseguiRun(strategia, n, porta)
				porta += n + 2
				if !ok {
					fmt.Printf("Timeout su %s N=%d run %d\n", strategia, n, r)
					continue
				}
				fmt.Fprintf(f, "%s,%d,%d,%.2f,%.2f,%d\n", strategia, n, r, r50, r100, rpcs)
				sum50 += r50
				sum100 += r100
				sumRPC += float64(rpcs)
				validi++
			}
			if validi > 0 {
				fmt.Printf("%-10s | %2d | %8.2f | %9.2f | %9.1f\n",
					strategia, n, sum50/float64(validi), sum100/float64(validi), sumRPC/float64(validi))
			}
		}
	}
	fmt.Println("\nSalvato tutto in risultati.csv")
}
