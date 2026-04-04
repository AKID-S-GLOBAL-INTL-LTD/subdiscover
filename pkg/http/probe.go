package http

import (
    "fmt"
    "net/http"
    "time"
)

type ProbeResult struct {
    Subdomain  string
    URL        string
    StatusCode int
    IsAlive    bool
}

func Probe(subdomain string) *ProbeResult {
    urls := []string{
        fmt.Sprintf("https://%s", subdomain),
        fmt.Sprintf("http://%s", subdomain),
    }
    
    client := &http.Client{Timeout: 5 * time.Second}
    
    for _, url := range urls {
        resp, err := client.Get(url)
        if err == nil {
            defer resp.Body.Close()
            return &ProbeResult{
                Subdomain:  subdomain,
                URL:        url,
                StatusCode: resp.StatusCode,
                IsAlive:    true,
            }
        }
    }
    
    return &ProbeResult{Subdomain: subdomain, IsAlive: false}
}
