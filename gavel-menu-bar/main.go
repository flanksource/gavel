package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
)

func main() {
	address := flag.String("url", "http://localhost:9092", "Gavel dashboard origin")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	origin, err := dashboardOrigin(*address)
	if err != nil {
		log.Fatal(err)
	}
	if err := runMenuBar(dashboard{url: origin}); err != nil {
		log.Fatal(err)
	}
}

func dashboardOrigin(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", fmt.Errorf("--url must be the HTTP or HTTPS origin of a Gavel dashboard")
	}
	return u.Scheme + "://" + u.Host, nil
}
