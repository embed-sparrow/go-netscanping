package main

import (
	"flag"
	"fmt"
	probing "github.com/prometheus-community/pro-bing"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"
)

func main() {
	var host string
	var scan bool
	var portInput string

	flag.StringVar(&host, "host", "www.google.com", "Type -host [url] to ping a host server.")
	flag.BoolVar(&scan, "scan", false, "Enables TCP scanning mode via the -scan flag")

	flag.StringVar(&portInput, "ports", "80", "Enter a single port or comma-separated list, (e.g. -ports 22,80,443)")

	flag.Parse()

	if scan {
		portInput = strings.Map(func(r rune) rune {
			if (r >= '0' && r <= '9') || r == ',' || r == ' ' {
				return r
			}

			return -1
		}, portInput)

		portList := strings.Split(portInput, ",")

		for _, portStr := range portList {

			portStr = strings.TrimSpace(portStr)

			if portStr == "" {
				continue
			}

			p, err := strconv.Atoi(portStr)
			if err != nil {
				fmt.Printf("Error: '%s' is not a valid port number.\n", portStr)
				continue
			}

			scanner(host, p)
		}
		return
	}

	pinger, err := probing.NewPinger(host)
	if err != nil {
		panic(err)
	}

	pinger.SetPrivileged(false)

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		for _ = range c {
			pinger.Stop()
		}
	}()

	pinger.OnRecv = func(pkt *probing.Packet) {
		fmt.Printf("%d bytes from %s: icmp_seq=%d time=%v\n",
			pkt.Nbytes, pkt.IPAddr, pkt.Seq, pkt.Rtt)
	}

	pinger.OnDuplicateRecv = func(pkt *probing.Packet) {
		fmt.Printf("%d bytes from %s: icmp_seq=%d time=%v ttl=%v (DUP!\n)",
			pkt.Nbytes, pkt.IPAddr, pkt.Seq, pkt.Rtt, pkt.TTL)
	}

	pinger.OnFinish = func(stats *probing.Statistics) {
		fmt.Printf("\n--- %s ping statistics ---\n", stats.Addr)
		fmt.Printf("%d packets transmitted, %d packets received, %v%% packet loss\n",
			stats.PacketsSent, stats.PacketsRecv, stats.PacketLoss)
		fmt.Printf("round-trip min/avg/max/stddev = %v/%v/%v/%v\n",
			stats.MinRtt, stats.AvgRtt, stats.MaxRtt,
			stats.StdDevRtt)
	}

	fmt.Printf("PING %s (%s):\n", pinger.Addr(), pinger.IPAddr())
	err = pinger.Run()
	if err != nil {
		panic(err)
	}
}

func scanner(target string, port int) {
	address := fmt.Sprintf("%s:%d", target, port)

	conn, err := net.DialTimeout("tcp", address, 2*time.Second)

	if err != nil {
		fmt.Printf("Port %d on %s is CLOSED or FIREWALLED\n", port, target)
		return
	}

	fmt.Printf("Port %d on %s is OPEN\n", port, target)

	conn.Close()
}
