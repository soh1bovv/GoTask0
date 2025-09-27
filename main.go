package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// создаем канал для передачи чисел
	ch := make(chan int64, 10)

	// горутина для обработки сигнала SIGUSR1
	go func() {
		// создаем канал для получения сигналов
		time.Sleep(1 * time.Second)
		fmt.Printf("Waiting for SIGUSR1... PID: %d\n", os.Getpid()) // получение pid
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGUSR1)

		for {
			<-sigs
			fmt.Println("GET SIGUSR")
			os.Stdout.Sync() // принудительно очищаем буфер
		}
	}()

	// горутина для записи случайных чисел в канал
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			<-ticker.C
			num := rand.Int63()
			fmt.Printf("Ticked new value: %d\n", num)
			// запись числа в канал
			ch <- num
		}
	}()

	// горутина для обработки чисел из канала
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			<-ticker.C
			var elems []int64
			for len(ch) > 0 {
				elems = append(elems, <-ch)
			}
			fmt.Printf("Processed elems: %v\n", elems)
		}
	}()

	// чтобы программа не завершалась без сигнаоа
	select {}
}
