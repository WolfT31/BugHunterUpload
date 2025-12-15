package main

import (
    "bufio"
    "crypto/tls"
    "fmt"
    "net"
    "net/http"
    "os"
    "os/exec"
    "runtime"
    "strconv"
    "strings"
    "sync"
    "time"
)

const (
    Gray    = "\033[90m"
    Green   = "\033[32m"
    Magenta = "\033[36m"
    Yellow  = "\033[33m"
    Red     = "\033[31m"
    Cyan    = "\033[96m"
    Reset   = "\033[0m"
)

const (
    bufferSize        = 100
    connectionTimeout = 3 * time.Second
    retryAttempts     = 0
)

const banner = `
` + Green + `██╗    ██╗ ██████╗ ██╗     ███████╗
██║    ██║██╔═══██╗██║     ██╔════╝
██║ █╗ ██║██║   ██║██║     █████╗  
██║███╗██║██║   ██║██║     ██╔══╝  
╚███╔███╔╝╚██████╔╝███████╗██║     
 ╚══╝╚══╝  ╚═════╝ ╚══════╝╚═╝  Creator: @Wolftz 
               ░█░█░█▀█░█▀▀░▀█▀░░░█▀▀░█▀▀░█▀█░█▀█
               ░█▀█░█░█░▀▀█░░█░░░░▀▀█░█░░░█▀█░█░█
               ░▀░▀░▀▀▀░▀▀▀░░▀░░░░▀▀▀░▀▀▀░▀░▀░▀░▀
` + Reset + `
`

type Result struct {
    Domain     string
    StatusCode int
    Error      error
    Duration   time.Duration
}

type StatusChecker struct {
    client            *http.Client
    successfulDomains []string
    mu                sync.Mutex
    startTime         time.Time
    totalDomains      int
    processedDomains  int
}

func clearScreen() {
    switch runtime.GOOS {
    case "linux", "darwin":
        cmd := exec.Command("clear")
        cmd.Stdout = os.Stdout
        cmd.Run()
    case "windows":
        cmd := exec.Command("cmd", "/c", "cls")
        cmd.Stdout = os.Stdout
        cmd.Run()
    default:
        fmt.Print("\033[2J\033[H")
    }
}

func simpleAnimation(text string, duration time.Duration) {
    frames := []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"}
    start := time.Now()
    i := 0
    
    for time.Since(start) < duration {
        fmt.Printf("\r%s %s %s", Cyan, frames[i%len(frames)], text)
        i++
        time.Sleep(100 * time.Millisecond)
    }
    fmt.Printf("\r%s ✅ %s%s\n", Green, text, Reset)
}

func showStartupAnimation(totalHosts int) {
    fmt.Printf("\n%s%s%s\n", Magenta, banner, Reset)
    
    // Simple animations without complex countdowns
    simpleAnimation("Checking Connection...", 2*time.Second)
    
    if checkInternetConnection() {
        fmt.Printf("%s ⚠️  Internet Connection Detected 📡%s\n\n", Red, Reset)
        fmt.Printf("%s💡 For better results scan offline%s\n", Yellow, Reset)
    } else {
        fmt.Printf("%s✅ No Internet Connection Detected%s\n", Green, Reset)
        fmt.Printf("%s🎯 Perfect for offline scanning!%s\n", Green, Reset)
    }
    
    time.Sleep(3 * time.Second)
    
    simpleAnimation("Counting Hosts...", 3*time.Second)
    fmt.Printf("%s 📝 Found %d hosts from the txt file%s\n", Green, totalHosts, Reset)
    
    simpleAnimation("Establishing connection...", 2*time.Second)
    simpleAnimation("Final Checking...", 4*time.Second)
    
    fmt.Printf("%s ⚠️  Please make sure you don't have internet while scanning for better results...%s\n", Green, Reset)
    time.Sleep(5 * time.Second)
    
    clearScreen()
    fmt.Printf("\n%s%s%s\n", Magenta, banner, Reset)
}

func checkInternetConnection() bool {
    client := &http.Client{Timeout: 3 * time.Second}
    _, err := client.Get("https://www.google.com")
    return err == nil
}

// ... REST OF YOUR ORIGINAL CODE REMAINS THE SAME ...
func NewStatusChecker(totalDomains int) *StatusChecker {
    transport := &http.Transport{
        DialContext: (&net.Dialer{
            Timeout:   connectionTimeout,
            KeepAlive: 10 * time.Second,
        }).DialContext,
        TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
        MaxIdleConns:          500,
        MaxIdleConnsPerHost:   100,
        IdleConnTimeout:       10 * time.Second,
        DisableKeepAlives:     false,
        DisableCompression:    true,
    }

    return &StatusChecker{
        client: &http.Client{
            Transport: transport,
            Timeout:   connectionTimeout,
        },
        startTime:    time.Now(),
        totalDomains: totalDomains,
    }
}

func (sc *StatusChecker) checkDomain(domain string) Result {
    start := time.Now()
    if !strings.HasPrefix(domain, "http") {
        domain = "https://" + domain
    }

    resp, err := sc.client.Get(domain)
    if err != nil {
        return Result{
            Domain:   domain,
            Error:    err,
            Duration: time.Since(start),
        }
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 1 && resp.StatusCode <= 500 {
        sc.mu.Lock()
        domain = strings.TrimPrefix(domain, "https://")
        sc.successfulDomains = append(sc.successfulDomains, domain)
        sc.mu.Unlock()
    }

    return Result{
        Domain:     domain,
        StatusCode: resp.StatusCode,
        Duration:   time.Since(start),
    }
}

func (sc *StatusChecker) worker(domains <-chan string, results chan<- Result, wg *sync.WaitGroup) {
    defer wg.Done()
    for domain := range domains {
        results <- sc.checkDomain(domain)
    }
}

func (sc *StatusChecker) processResults(results <-chan Result) {
    for result := range results {
        sc.mu.Lock()
        sc.processedDomains++
        percentage := float64(sc.processedDomains) / float64(sc.totalDomains) * 100
        sc.mu.Unlock()

        if result.Error != nil {
            fmt.Printf("%s%-50s 000 Failed (%.2fs) ---> %6.1f%%%s\n",
                Gray, result.Domain, result.Duration.Seconds(), percentage, Reset)
        } else {
            fmt.Printf("%s%-50s %d %s (%.2fs) ---> %6.1f%%%s\n",
                Green, result.Domain, result.StatusCode, http.StatusText(result.StatusCode),
                result.Duration.Seconds(), percentage, Reset)
        }
    }
}

func (sc *StatusChecker) printGreenDomains() {
    fmt.Printf("\n%s----● Successful Domains ●----%s\n", Magenta, Reset)
    for _, domain := range sc.successfulDomains {
        fmt.Println(Green + domain + Reset)
    }
}

func main() {
    if len(os.Args) < 2 {
        fmt.Printf("%sUsage: %s <hostfile>%s\n", Green, os.Args[0], Reset)
        os.Exit(1)
    }

    clearScreen()

    file, err := os.Open(os.Args[1])
    if err != nil {
        fmt.Printf("%sError: Unable to open file - %v%s\n", Magenta, err, Reset)
        os.Exit(1)
    }
    defer file.Close()

    var domainsList []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        domain := strings.TrimSpace(scanner.Text())
        if domain != "" {
            domainsList = append(domainsList, domain)
        }
    }

    totalDomains := len(domainsList)
    if totalDomains == 0 {
        fmt.Printf("%sNo domains found in the file.%s\n", Magenta, Reset)
        os.Exit(1)
    }

    showStartupAnimation(totalDomains)

    fmt.Print("\n" + Cyan + "Enter Scan Speed [example 50]: " + Reset)
    var numWorkers int
    for {
        input := ""
        fmt.Scanln(&input)
        speed, err := strconv.Atoi(input)
        if err != nil || speed <= 0 {
            fmt.Print(Red + "Invalid input. Enter a positive number: " + Reset)
            continue
        }
        numWorkers = speed
        break
    }
   
    checker := NewStatusChecker(totalDomains)
    domains := make(chan string, bufferSize)
    results := make(chan Result, bufferSize)

    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go checker.worker(domains, results, &wg)
    }

    go func() {
        for _, domain := range domainsList {
            domains <- domain
        }
        close(domains)
    }()

    go func() {
        wg.Wait()
        close(results)
    }()

    checker.processResults(results)

    duration := time.Since(checker.startTime)
    fmt.Printf("\n%s----● Summary ●----%s\n", Magenta, Reset)
    fmt.Printf("Total domains checked: %d\n", totalDomains)
    fmt.Printf("Successful domains: %d\n", len(checker.successfulDomains))
    fmt.Printf("Failed domains: %d\n", totalDomains-len(checker.successfulDomains))
    fmt.Printf("Total time taken: %.2fs\n", duration.Seconds())
    if totalDomains > 0 {
        fmt.Printf("Average time per domain: %.2fs\n", duration.Seconds()/float64(totalDomains))
    }

    checker.printGreenDomains()
}
