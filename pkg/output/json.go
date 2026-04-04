package output

import (
    "encoding/json"
    "os"
    "time"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/resolver"
)

type ScanResult struct {
    Domain      string              `json:"domain"`
    Timestamp   time.Time           `json:"timestamp"`
    Subdomains  []string            `json:"subdomains"`
    IPs         map[string][]string `json:"ips"`
}

func SaveJSON(filename string, domain string, results []*resolver.Result) error {
    output := ScanResult{
        Domain:     domain,
        Timestamp:  time.Now(),
        Subdomains: make([]string, len(results)),
        IPs:        make(map[string][]string),
    }
    
    for i, res := range results {
        output.Subdomains[i] = res.Subdomain
        output.IPs[res.Subdomain] = res.IPs
    }
    
    data, err := json.MarshalIndent(output, "", "  ")
    if err != nil {
        return err
    }
    
    return os.WriteFile(filename, data, 0644)
}
