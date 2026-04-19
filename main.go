package main

import (
	"cluedo/config"
	"cluedo/tui"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		fmt.Fprintf(os.Stderr, "AI players will not be available without a valid config.yaml.\n")
		cfg = &config.Config{}
	}

	// Configure HTTP proxy if specified
	if cfg.ProxyURL != "" {
		proxyURL, err := url.Parse(cfg.ProxyURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: invalid proxy_url %q: %v\n", cfg.ProxyURL, err)
		} else {
			http.DefaultTransport = &http.Transport{
				Proxy:           http.ProxyURL(proxyURL),
				TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.InsecureTLS},
			}
		}
	} else if cfg.InsecureTLS {
		http.DefaultTransport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	m := tui.New(cfg.AnthropicAPIKey)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
