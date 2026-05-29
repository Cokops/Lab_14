package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"zad14/internal/aggregator"
	"zad14/internal/parser"
)

func main() {
	logFile := flag.String("log-file", "logs_10k.txt", "Path to log file")
	cpuprofile := flag.String("cpuprofile", "", "write cpu profile to file")
	memprofile := flag.String("memprofile", "", "write memory profile to file")
	flag.Parse()

	// Профилирование CPU
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal("could not create CPU profile: ", err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	file, err := os.Open(*logFile)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	start := time.Now()

	agg := aggregator.NewWindowAggregation()
	count := 0

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		entry, err := parser.ParseLogLine(line)
		if err != nil {
			log.Printf("parse error: %v", err)
			continue
		}

		aggregator.AddEntry(agg, entry)
		count++
	}

	// Проверка ошибок сканера
	if err := scanner.Err(); err != nil {
		log.Printf("scanner error: %v", err)
	}

	duration := time.Since(start)

	// Чтение статистики памяти
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Вывод в stdout — для парсинга Python
	fmt.Printf(`{
	"language": "Go",
	"execution_time": %f,
	"memory_usage_mb": %f,
	"log_lines": %d,
	"throughput": %f,
	"timestamp": "%s"
}
`,
		duration.Seconds(),
		float64(memStats.Alloc)/1024/1024,
		count,
		float64(count)/duration.Seconds(),
		time.Now().Format("2006-01-02T15:04:05"),
	)

	// Профилирование памяти
	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			log.Printf("could not create memory profile: %v", err)
			return
		}
		defer f.Close()
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Printf("could not write memory profile: %v", err)
		}
	}
}
