// One-off: seed a local API's ah_cache with real blackwater data so the
// Gold tab can be tested offline. Writes the SQLite file directly with
// modernc.org/sqlite (same driver the API uses).
//
//	go run scripts/seed/main.go [dbPath]
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

const (
	bwBase = "https://blackwater.exchange"
	bwPath = "/m/eu/15/124"
	bwAPI  = "/api/site/markets/eu/15/124"
	ua     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0.0.0 Safari/537.36"
)

func main() {
	dbPath := "C:\\Repos\\MunkeHub\\api\\test_gold.db"
	if len(os.Args) > 1 {
		dbPath = os.Args[1]
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Timeout: 30 * time.Second, Jar: jar}

	req, _ := http.NewRequest("POST", bwBase+"/api/site/session", nil)
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Referer", bwBase+bwPath)
	req.Header.Set("Origin", bwBase)
	res, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	res.Body.Close()
	fmt.Println("session:", res.StatusCode)

	save := func(key, path string) bool {
		r, err := http.NewRequest("GET", bwBase+path, nil)
		if err != nil {
			return false
		}
		r.Header.Set("User-Agent", ua)
		r.Header.Set("Referer", bwBase+bwPath)
		resp, err := client.Do(r)
		if err != nil {
			fmt.Println("  err", key, err)
			return false
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !json.Valid(body) {
			fmt.Println("  skip", key, resp.StatusCode)
			return false
		}
		_, err = db.Exec(`
			INSERT INTO ah_cache (key, body, fetched_at) VALUES (?, ?, datetime('now'))
			ON CONFLICT (key) DO UPDATE SET body = excluded.body, fetched_at = datetime('now')`,
			key, string(body))
		if err != nil {
			fmt.Println("  db err", key, err)
			return false
		}
		fmt.Println("  ok", key, len(body), "bytes")
		return true
	}

	save("summary", bwAPI+"/summary")
	// items pages (the tracked 2,000) — needed for listingIndex
	for pg := 1; pg <= 20; pg++ {
		save(fmt.Sprintf("items:%d", pg),
			fmt.Sprintf("%s/items?sort=sold&dir=desc&limit=100&page=%d", bwAPI, pg))
	}
	for _, prof := range []int{171, 185, 164, 197} {
		save(fmt.Sprintf("crafting:%d:1", prof),
			fmt.Sprintf("%s/crafting?profession=%d&per=100&page=1&filter=priced&sort=profit&dir=desc", bwAPI, prof))
	}
	fmt.Println("seeded", dbPath)
}