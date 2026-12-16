// lanyard-kv saves the current Spotify track to Lanyard KV ("last_played") so the site can show it after playback stops.
// The key goes in .env next to the binary: LANYARD_KEY=...
// Build: see build.ps1
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	uid   = "66056020786425856"
	kvKey = "last_played"
)

type spotify struct {
	TrackID     *string `json:"track_id"`
	Song        string  `json:"song"`
	Artist      string  `json:"artist"`
	AlbumArtURL *string `json:"album_art_url"`
}

type message struct {
	Op int    `json:"op"`
	T  string `json:"t"`
	D  struct {
		HeartbeatInterval int               `json:"heartbeat_interval"`
		Spotify           *spotify          `json:"spotify"`
		KV                map[string]string `json:"kv"`
	} `json:"d"`
}

var (
	apiKey string
	saved  string // track id of the last value written (or already in KV)
	client = &http.Client{Timeout: 15 * time.Second}
)

func loadKey() string {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Open(filepath.Join(filepath.Dir(exe), ".env"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if key, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "LANYARD_KEY="); ok && key != "" {
			return key
		}
	}
	log.Fatal("LANYARD_KEY is not set in .env")
	return ""
}

func save(s *spotify) {
	id := s.Song + ":" + s.Artist
	if s.TrackID != nil {
		id = *s.TrackID
	}
	if id == saved {
		return
	}

	value, _ := json.Marshal(map[string]any{"id": id, "track_id": s.TrackID, "song": s.Song, "artist": s.Artist, "album_art_url": s.AlbumArtURL})
	req, _ := http.NewRequest(http.MethodPut, "https://api.lanyard.rest/v1/users/"+uid+"/kv/"+kvKey, strings.NewReader(string(value)))
	req.Header.Set("Authorization", apiKey)

	resp, err := client.Do(req)
	if err != nil {
		log.Println("KV write failed:", err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		log.Println("KV write failed:", resp.Status)
		return
	}

	saved = id
	log.Println("saved:", s.Song, "-", s.Artist)
}

// run holds one socket connection until it drops
func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	conn, _, err := websocket.Dial(ctx, "wss://api.lanyard.rest/socket", nil)
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20) // default 32 KiB can be too small for INIT_STATE

	for {
		var msg message
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			return err
		}

		switch msg.Op {
		case 1: // subscribe and start heartbeating
			if err := wsjson.Write(ctx, conn, map[string]any{"op": 2, "d": map[string]string{"subscribe_to_id": uid}}); err != nil {
				return err
			}
			go func(interval time.Duration) {
				ticker := time.NewTicker(interval)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C: // a stuck or failed write means a dead socket (e.g. after sleep), so drop it
						wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
						err := wsjson.Write(wctx, conn, map[string]int{"op": 3})
						wcancel()
						if err != nil {
							cancel()
							return
						}
					}
				}
			}(time.Duration(msg.D.HeartbeatInterval) * time.Millisecond)

		case 0:
			if msg.T == "INIT_STATE" { // don't rewrite what's already stored after a restart
				var stored struct{ ID string }
				json.Unmarshal([]byte(msg.D.KV[kvKey]), &stored)
				saved = stored.ID
			}
			if msg.D.Spotify != nil {
				save(msg.D.Spotify)
			}
		}
	}
}

func main() {
	apiKey = loadKey()

	backoff := time.Second
	for {
		start := time.Now()
		err := run()
		if time.Since(start) > time.Minute { // connection healthy
			backoff = time.Second
		}
		log.Println("disconnected:", err, "- retrying in", backoff)
		time.Sleep(backoff)
		backoff = min(backoff*2, time.Minute)
	}
}
