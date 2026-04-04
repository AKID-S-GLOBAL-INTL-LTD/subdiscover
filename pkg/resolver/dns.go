package resolver

import (
    "context"
    "fmt"
    "sync"
    "time"
    "github.com/miekg/dns"
)

type Result struct {
    Subdomain string
    IPs       []string
    Error     error
}

type Resolver struct {
    client  *dns.Client
    servers []string
    retries int
    timeout time.Duration
    cache   sync.Map
}

func NewResolver(timeout time.Duration, retries int) *Resolver {
    return &Resolver{
        client: &dns.Client{Timeout: timeout},
        servers: []string{"1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53"},
        retries: retries,
        timeout: timeout,
    }
}

func (r *Resolver) Resolve(ctx context.Context, subdomain string) *Result {
    // Check cache
    if cached, ok := r.cache.Load(subdomain); ok {
        return cached.(*Result)
    }
    
    for attempt := 0; attempt < r.retries; attempt++ {
        for _, server := range r.servers {
            ips, err := r.query(subdomain, server)
            if err == nil && len(ips) > 0 {
                result := &Result{Subdomain: subdomain, IPs: ips}
                r.cache.Store(subdomain, result)
                return result
            }
        }
        time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
    }
    
    return &Result{Subdomain: subdomain, Error: fmt.Errorf("no resolution")}
}

func (r *Resolver) query(subdomain, server string) ([]string, error) {
    m := new(dns.Msg)
    m.SetQuestion(dns.Fqdn(subdomain), dns.TypeA)
    m.RecursionDesired = true
    
    resp, _, err := r.client.Exchange(m, server)
    if err != nil {
        return nil, err
    }
    
    var ips []string
    for _, ans := range resp.Answer {
        if a, ok := ans.(*dns.A); ok {
            ips = append(ips, a.A.String())
        }
    }
    return ips, nil
}
