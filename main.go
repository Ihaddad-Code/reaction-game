package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	const rounds = 5
	var times []time.Duration
	falseStarts := 0

	fmt.Println("Jeu de réflexe — appuie sur Entrée dès que « GO! » s'affiche.")
	fmt.Println("Appuie sur Entrée pour commencer chaque manche. Tape 'q' puis Entrée pour quitter.\n")

	for r := 1; r <= rounds; r++ {
		fmt.Printf("Manche %d/%d — prêt ? (Entrée pour armer) ", r, rounds)
		line, _ := reader.ReadString('\n')
		if strings.TrimSpace(line) == "q" {
			break
		}

		inputCh := make(chan string, 1)
		go func() {
			l, _ := reader.ReadString('\n')
			inputCh <- l
		}()

		wait := time.Duration(1500+rand.Intn(2500)) * time.Millisecond
		timer := time.NewTimer(wait)

		fmt.Print("… Attends le signal… ")

		select {
		case l := <-inputCh:
			if strings.TrimSpace(l) == "q" {
				fmt.Println("\n🚪 Quitter demandé.")
				return
			}
			fmt.Println("Trop tôt ! Faux départ.")
			falseStarts++
			continue

		case <-timer.C:
			fmt.Print("\rGO!                        \n")
			start := time.Now()

			l := <-inputCh
			if strings.TrimSpace(l) == "q" {
				fmt.Println("🚪 Quitter demandé.")
				return
			}
			elapsed := time.Since(start)
			times = append(times, elapsed)
			fmt.Printf("Temps : %d ms\n\n", elapsed.Milliseconds())
		}
	}

	if len(times) == 0 {
		fmt.Println("Aucun temps enregistré. À la prochaine !")
		return
	}

	best, worst, avg := stats(times)
	fmt.Println("===== Résultats =====")
	fmt.Printf("Manches valides : %d / %d\n", len(times), rounds)
	fmt.Printf("Faux départs    : %d\n", falseStarts)
	fmt.Printf("Meilleur        : %d ms\n", best.Milliseconds())
	fmt.Printf("Moyen           : %d ms\n", avg.Milliseconds())
	fmt.Printf("Pire            : %d ms\n", worst.Milliseconds())
	fmt.Println("====================")
}

func stats(ts []time.Duration) (best, worst, avg time.Duration) {
	best = ts[0]
	worst = ts[0]
	var sum time.Duration
	for _, t := range ts {
		if t < best {
			best = t
		}
		if t > worst {
			worst = t
		}
		sum += t
	}
	avg = time.Duration(math.Round(float64(sum) / float64(len(ts))))
	return
}