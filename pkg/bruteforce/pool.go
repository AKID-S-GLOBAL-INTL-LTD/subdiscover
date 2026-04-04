package bruteforce

import (
    "context"
    "sync"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/resolver"
)

type Pool struct {
    resolver *resolver.Resolver
    workers  int
}

func NewPool(r *resolver.Resolver, workers int) *Pool {
    return &Pool{resolver: r, workers: workers}
}

func (p *Pool) ResolveAll(ctx context.Context, subdomains []string) []*resolver.Result {
    var wg sync.WaitGroup
    results := make(chan *resolver.Result, len(subdomains))
    
    // Create worker pool
    for i := 0; i < p.workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for _, sub := range subdomains {
                select {
                case <-ctx.Done():
                    return
                default:
                    results <- p.resolver.Resolve(ctx, sub)
                }
            }
        }()
    }
    
    // Close results when done
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Collect results
    var allResults []*resolver.Result
    for result := range results {
        if result.Error == nil && len(result.IPs) > 0 {
            allResults = append(allResults, result)
        }
    }
    
    return allResults
}
