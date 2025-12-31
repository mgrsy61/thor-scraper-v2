package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/html"
	"golang.org/x/net/proxy"
)

type IOC struct {
	Type        string `json:"type"`
	Value       string `json:"value"`
	CollectedAt string `json:"collected_at"`
}

func main() {

	fmt.Println("[*] Thor Scraper v2 başlatıldı")

	// -------- scan_report.log --------
	reportFile, err := os.OpenFile(
		"scan_report.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		fmt.Println("scan_report.log açılamadı:", err)
		return
	}
	defer reportFile.Close()

	// -------- Klasörler --------
	os.MkdirAll("output/html", 0755)
	os.MkdirAll("output/screenshots", 0755)

	// -------- Tor HTTP Client --------
	client := createTorClient()

	// -------- Chrome (Tor) --------
	chromeCtx := createChromeContext()
	defer chromeCtx.cancel()

	// -------- Targets --------
	targets := readTargets("targets.txt")

	htmlFiles := []string{}

	for i, target := range targets {
		fmt.Println("[*] İşleniyor:", target)
		htmlFile := fetchHTML(client, target, i+1, reportFile)
		if htmlFile != "" {
			htmlFiles = append(htmlFiles, htmlFile)
		}
		takeScreenshot(chromeCtx.ctx, target, i+1)
	}

	extractLinks(htmlFiles)
	filterOnionLinks()
	generateIOC()

	fmt.Println("[+] İşlem tamamlandı")
}

// ---------------- TOR CLIENT ----------------

func createTorClient() *http.Client {
	dialer, _ := proxy.SOCKS5("tcp", "127.0.0.1:9150", nil, proxy.Direct)
	return &http.Client{
		Transport: &http.Transport{Dial: dialer.Dial},
		Timeout:   30 * time.Second,
	}
}

// ---------------- CHROME ----------------

type chromeContext struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func createChromeContext() chromeContext {
	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer("socks5://127.0.0.1:9150"),
		chromedp.Flag("headless", true),
	)
	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)
	return chromeContext{ctx, cancel}
}

// ---------------- TARGETS ----------------

func readTargets(path string) []string {
	file, _ := os.Open(path)
	defer file.Close()

	var targets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			targets = append(targets, line)
		}
	}
	return targets
}

// ---------------- FETCH HTML ----------------

func fetchHTML(client *http.Client, target string, index int, report *os.File) string {

	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return ""
	}

	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
	)

	resp, err := client.Do(req)
	if err != nil {
		report.WriteString(time.Now().UTC().Format(time.RFC3339) +
			" | " + target + " | FAIL | connection_error\n")
		return ""
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fileName := fmt.Sprintf("output/html/site_%d.html", index)
	os.WriteFile(fileName, body, 0644)

	report.WriteString(time.Now().UTC().Format(time.RFC3339) +
		" | " + target + " | SUCCESS | " + resp.Status + "\n")

	fmt.Println("  [+] HTML kaydedildi:", fileName)
	return fileName
}

// ---------------- SCREENSHOT ----------------

func takeScreenshot(ctx context.Context, target string, index int) {
	var buf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(target),
		chromedp.Sleep(6*time.Second),
		chromedp.FullScreenshot(&buf, 90),
	)
	if err != nil {
		fmt.Println("  [!] Screenshot hatası:", err)
		return
	}
	os.WriteFile(fmt.Sprintf("output/screenshots/site_%d.png", index), buf, 0644)
	fmt.Println("  [+] Screenshot alındı")
}

// ---------------- LINK EXTRACTION ----------------

func extractLinks(files []string) {
	out, _ := os.Create("output/links.txt")
	defer out.Close()

	for _, f := range files {
		file, _ := os.Open(f)
		doc, _ := html.Parse(file)
		file.Close()
		walk(doc, out)
	}
}

func walk(n *html.Node, out *os.File) {
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				out.WriteString(a.Val + "\n")
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, out)
	}
}

// ---------------- FILTER + IOC ----------------

func filterOnionLinks() {
	in, _ := os.Open("output/links.txt")
	defer in.Close()

	out, _ := os.Create("output/links_onion.txt")
	defer out.Close()

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), ".onion") {
			out.WriteString(scanner.Text() + "\n")
		}
	}
}

func generateIOC() {
	in, _ := os.Open("output/links_onion.txt")
	defer in.Close()

	iocMap := make(map[string]bool)
	scanner := bufio.NewScanner(in)

	for scanner.Scan() {
		u, err := url.Parse(scanner.Text())
		if err == nil {
			iocMap[u.Hostname()] = true
		}
	}

	var iocs []IOC
	now := time.Now().UTC().Format(time.RFC3339)

	for d := range iocMap {
		iocs = append(iocs, IOC{
			Type:        "onion_domain",
			Value:       d,
			CollectedAt: now,
		})
	}

	data, _ := json.MarshalIndent(iocs, "", "  ")
	os.WriteFile("output/ioc_onion.json", data, 0644)
}
