package bruteforce

import (
    "bufio"
    "os"
    "strings"
)

type Wordlist struct {
    words []string
}

func LoadWordlist(path string) (*Wordlist, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    var words []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        word := strings.TrimSpace(scanner.Text())
        if word != "" && !strings.HasPrefix(word, "#") {
            words = append(words, word)
        }
    }
    
    return &Wordlist{words: words}, scanner.Err()
}

func (w *Wordlist) GenerateSubdomains(domain string) []string {
    result := make([]string, len(w.words))
    for i, word := range w.words {
        result[i] = word + "." + domain
    }
    return result
}

func (w *Wordlist) Size() int {
    return len(w.words)
}
