package sources

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"
    "time"
)

type CTLog struct {
    NameValue string `json:"name_value"`
}

func GetFromCTLogs(domain string) ([]string, error) {
    url := fmt.Sprintf("https://crt.sh/?q=%%.%s&output=json", domain)
    
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var logs []CTLog
    if err := json.NewDecoder(resp.Body).Decode(&logs); err != nil {
        return nil, err
    }
    
    subdomains := make(map[string]bool)
    for _, log := range logs {
        names := strings.Split(log.NameValue, "\n")
        for _, name := range names {
            name = strings.TrimPrefix(name, "*.")
            if strings.Contains(name, domain) && name != domain {
                subdomains[name] = true
            }
        }
    }
    
    result := make([]string, 0, len(subdomains))
    for s := range subdomains {
        result = append(result, s)
    }
    return result, nil
}
