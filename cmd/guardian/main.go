package main

import (
	"fmt"
	"log"
	"os"

	"github.com/miekg/dns"
	"github.com/spf13/cobra"
)

var version string

var rootCmd = &cobra.Command{
	Use:     "home-guardian",
	Short:   "A DNS proxy for parental control",
	Version: version,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("home-guardian failed to execute: %v\n", err)
		os.Exit(1)
	}
}

func init() {

}

func startServer() {
	server := &dns.Server{Addr: "127.0.0.1:1053", Net: "udp"}
	dns.HandleFunc(".", handleRequest)

	log.Println("DNS server listening on :1053/udp")
	if err := server.ListenAndServe(); err != nil {
		log.Printf("failed to start DNS server: %v\n", err)
	}
}

func handleRequest(w dns.ResponseWriter, r *dns.Msg) {
	fmt.Println("request received")
	msg := new(dns.Msg)
	msg.SetReply(r)
	msg.Authoritative = true

	log.Printf("Question: %s\n", r.Question[0].Name)

	_ = w.WriteMsg(msg)
}
