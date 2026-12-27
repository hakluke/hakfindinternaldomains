package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
)

// Taken from https://datatracker.ietf.org/doc/html/rfc5735
// plus RFC 6598 shared address space (CGNAT).
var reservedCIDRStrings = []string{
	"0.0.0.0/8",          // "This" Network RFC 1122, Section 3.2.1.3
	"10.0.0.0/8",         // Private-Use Networks RFC 1918
	"100.64.0.0/10",      // Shared Address Space RFC 6598
	"127.0.0.0/8",        // Loopback RFC 1122, Section 3.2.1.3
	"169.254.0.0/16",     // Link Local RFC 3927
	"172.16.0.0/12",      // Private-Use Networks RFC 1918
	"192.0.0.0/24",       // IETF Protocol Assignments RFC 5736
	"192.0.2.0/24",       // TEST-NET-1 RFC 5737
	"192.88.99.0/24",     // 6to4 Relay Anycast RFC 3068
	"192.168.0.0/16",     // Private-Use Networks RFC 1918
	"198.18.0.0/15",      // Network Interconnect
	"198.51.100.0/24",    // TEST-NET-2 RFC 5737
	"203.0.113.0/24",     // TEST-NET-3 RFC 5737
	"224.0.0.0/4",        // Multicast RFC 3171
	"240.0.0.0/4",        // Reserved for Future Use RFC 1112, Section 4
	"255.255.255.255/32", // Limited Broadcast RFC 919, Section 7
}

func parseReservedCIDRs() []net.IPNet {
	cidrs := make([]net.IPNet, 15)
	for _, cidrStr := range reservedCIDRStrings {
		_, cidr, _ := net.ParseCIDR(cidrStr)
		cidrs = append(cidrs, *cidr)
	}
	return cidrs
}

func isInternalIP(ip net.IP, cidrs []net.IPNet) bool {
	if ip == nil {
		return false
	}
	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return true
	}
	for _, cidr := range cidrs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

func hasInternalIP(ips []net.IP, cidrs []net.IPNet) bool {
	for _, ip := range ips {
		if isInternalIP(ip, cidrs) {
			return true
		}
	}
	return false
}

func main() {
	concurrencyPtr := flag.Int("t", 8, "Number of threads to utilise. Default is 8.")
	flag.Parse()
	cidrs := parseReservedCIDRs()

	work := make(chan string)
	go func() {
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			work <- s.Text()
		}
		close(work)
	}()

	wg := &sync.WaitGroup{}

	for i := 0; i < *concurrencyPtr; i++ {
		wg.Add(1)

		go doWork(work, wg, cidrs)
	}
	wg.Wait()
}

func doWork(work chan string, wg *sync.WaitGroup, cidrs []net.IPNet) {
	defer wg.Done()
	for text := range work {
		ips, err := net.LookupIP(text)
		if err != nil {
			log.Println("DNS resolve failed:", err)
			continue
		}
		if hasInternalIP(ips, cidrs) {
			fmt.Println(text, ips)
		}
	}
}
