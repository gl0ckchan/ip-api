package dataparse

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Storage struct {
	IPStat map[string]string
}

type Endpoint struct {
	URL    string
	Format string // json, xml, html
}

type XMLApiResponse struct {
	City string `xml:"city"`
}

var endpoints = map[string]*Endpoint{
	"ipinfo": {
		URL:    "https://ipinfo.io/%s/json",
		Format: "json",
	},
	"ipwhois": {
		URL:    "http://ipwho.is/%s",
		Format: "json",
	},
	"dbip": {
		URL:    "https://api.db-ip.com/v2/free/%s",
		Format: "json",
	},
	"ipapi": {
		URL:    "http://ip-api.com/xml/%s",
		Format: "xml",
	},
	"ipme": {
		URL:    "https://ip.me/ip/%s",
		Format: "html",
	},
}

func Parse(ip string) (string, int) {

	citiesChan := make(chan string, len(endpoints))
	var wg sync.WaitGroup

	for name, config := range endpoints {
		wg.Add(1)
		go func(name string, config *Endpoint) {
			defer wg.Done()
			city, err := fetchIPData(ip, config)
			if err != nil || city == "" {
				return
			}
			citiesChan <- city
		}(name, config)
	}

	go func() {
		wg.Wait()
		close(citiesChan)
	}()

	cities := make(map[string]int)
	totalCount := 0

	timeout := time.After(20 * time.Second)
	done := false

	for !done {
		select {
		case city, ok := <-citiesChan:
			if !ok {
				done = true
				break
			}
			cities[city]++
			totalCount++
		case <-timeout:
			done = true
		}
	}

	result := ""
	first := true
	for city, count := range cities {
		percentage := (count * 100) / totalCount
		if !first {
			result += ", "
		}
		result += fmt.Sprintf("%s (%d%%)", city, percentage)
		first = false
	}

	return result, totalCount
}

func fetchIPData(ip string, config *Endpoint) (string, error) {
	endpoint := fmt.Sprintf(config.URL, ip)

	r, err := http.Get(endpoint)
	if err != nil {
		return "", fmt.Errorf("failed to request %s: %w", endpoint, err)
	}
	defer r.Body.Close()

	if r.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d from %s", r.StatusCode, endpoint)
	}

	bodyRaw, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read body: %w", err)
	}

	switch config.Format {
	case "json":
		return parseJSON(bodyRaw)
	case "xml":
		return parseXML(bodyRaw)
	case "html":
		return parseHTML(bodyRaw)
	default:
		return "", fmt.Errorf("unsupported format: %s", config.Format)
	}
}

func parseJSON(data []byte) (string, error) {
	var jsonData map[string]any
	err := json.Unmarshal(data, &jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	city, ok := jsonData["city"]
	if !ok || city == nil {
		return "", fmt.Errorf("city not found in response")
	}

	return fmt.Sprintf("%v", city), nil
}

func parseXML(data []byte) (string, error) {
	var response XMLApiResponse
	err := xml.Unmarshal(data, &response)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal XML: %w", err)
	}

	if response.City == "" {
		return "", fmt.Errorf("city not found in response")
	}

	return response.City, nil
}

func parseHTML(data []byte) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	city := doc.Find("th:contains('City:')").Parent().Find("td code").First().Text()
	city = strings.TrimSpace(city)

	if city == "" || city == "None" {
		return "", fmt.Errorf("city not found in HTML response")
	}

	return city, nil
}
