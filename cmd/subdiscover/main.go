package main

import (
    "context"
    "flag"
    "fmt"
    "os"
    "os/signal"
    "time"
    
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/bruteforce"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/http"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/output"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/resolver"
    "github.com/AKID-S-GLOBAL-INTL-LTD/subdiscover/pkg/sources"
)

func main() {
    domain := flag.String("d", "", "Target domain")
    threads := flag.Int("t", 50, "Number of threads")
    outputFile := flag.String("o", "", "Output JSON file")
    enableHTTP := flag.Bool("http", false, "Enable HTTP probing")
    enableCT := flag.Bool("ct", true, "Enable CT logs")
    verbose := flag.Bool("v", false, "Verbose output")
    
    flag.Parse()
    
    if *domain == "" {
        fmt.Println("Usage: subdiscover -d example.com [-t 50] [-o results.json] [-http] [-v]")
        os.Exit(1)
    }
    
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    // Handle Ctrl+C
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt)
    go func() {
        <-sigChan
        fmt.Println("\n[!] Interrupted")
        cancel()
    }()
    
    fmt.Printf("[+] Scanning: %s\n", *domain)
    if *verbose {
        fmt.Printf("[*] Threads: %d, HTTP probing: %v, CT logs: %v\n", *threads, *enableHTTP, *enableCT)
    }
    
    startTime := time.Now()
    
    // Collect subdomains
    allSubdomains := make(map[string]bool)
    
    // Load wordlist
    wordlist, err := bruteforce.LoadWordlist("wordlists/subdomains.txt")
    if err != nil {
        fmt.Printf("[-] Error loading wordlist: %v\n", err)
        os.Exit(1)
    }
    fmt.Printf("[+] Loaded %d words\n", wordlist.Size())
    
    // Add wordlist subdomains
    for _, sub := range wordlist.GenerateSubdomains(*domain) {
        allSubdomains[sub] = true
    }
    
    // Get from CT logs
    if *enableCT {
        fmt.Println("[*] Querying CT logs...")
        ctSubs, err := sources.GetFromCTLogs(*domain)
        if err == nil {
            fmt.Printf("[+] Found %d from CT logs\n", len(ctSubs))
            for _, sub := range ctSubs {
                allSubdomains[sub] = true
            }
        } else if *verbose {
            fmt.Printf("[-] CT logs error: %v\n", err)
        }
    }
    
    // Convert to slice
    subdomainsList := make([]string, 0, len(allSubdomains))
    for s := range allSubdomains {
        subdomainsList = append(subdomainsList, s)
    }
    fmt.Printf("[+] Total to scan: %d\n", len(subdomainsList))
    
    // DNS Resolution
    fmt.Println("[*] Starting DNS resolution...")
    dnsResolver := resolver.NewResolver(2*time.Second, 2)
    pool := bruteforce.NewPool(dnsResolver, *threads)
    
    results := pool.ResolveAll(ctx, subdomainsList)
    fmt.Printf("[+] Found %d active subdomains\n", len(results))
    
    // Print results
    fmt.Println("\n[+] Discovered subdomains:")
    for _, res := range results {
        fmt.Printf("    %s -> %v\n", res.Subdomain, res.IPs)
    }
    
    // HTTP probing
    if *enableHTTP && len(results) > 0 {
        fmt.Println("\n[*] Probing HTTP/HTTPS...")
        liveCount := 0
        for _, res := range results {
            probe := http.Probe(res.Subdomain)
            if probe.IsAlive {
                liveCount++
                fmt.Printf("    [WEB] %s -> %s (%d)\n", 
                    probe.Subdomain, probe.URL, probe.StatusCode)
            }
        }
        fmt.Printf("[+] Found %d live websites\n", liveCount)
    }
    
    // Save results
    if *outputFile != "" {
        fmt.Printf("\n[*] Saving results to %s\n", *outputFile)
        if err := output.SaveJSON(*outputFile, *domain, results); err != nil {
            fmt.Printf("[-] Error saving: %v\n", err)
        } else if *verbose {
            fmt.Println("[+] Results saved successfully")
        }
    }
    
    fmt.Printf("\n[+] Completed in %s\n", time.Since(startTime))
}
