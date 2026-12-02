// Package rss converts crawler snapshots into RSS 2.0 feeds.
package rss

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/solarhell/hot-search-crawler/internal/crawl"
)

type rssDocument struct {
	XMLName xml.Name `xml:"rss"`
	Version string  `xml:"version,attr"`
	Channel channel `xml:"channel"`
}

type channel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate"`
	Items         []item    `xml:"item"`
}

type item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link,omitempty"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// Generate creates an RSS 2.0 document. An empty platform includes every
// successful board; otherwise only the named platform is included.
func Generate(snapshot crawl.Snapshot, platform, baseURL string) ([]byte, error) {
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		return nil, fmt.Errorf("base URL must not be empty")
	}

	title := "全平台热搜"
	if platform != "" {
		title = platformName(snapshot, platform)
		if title == "" {
			return nil, fmt.Errorf("platform %q not found in snapshot", platform)
		}
	}
	items := make([]item, 0)
	for _, board := range snapshot.Boards {
		if !board.OK || (platform != "" && board.Platform != platform) {
			continue
		}
		for _, entry := range board.Items {
			link := entry.URL
			if link == "" {
				link = baseURL + "/latest.json"
			}
			description := fmt.Sprintf("平台：%s；排名：%d", board.Name, entry.Rank)
			if entry.HotText != "" {
				description += "；热度：" + entry.HotText
			} else if entry.Hot > 0 {
				description += "；热度：" + strconv.FormatInt(entry.Hot, 10)
			}
			if entry.Tag != "" {
				description += "；标签：" + entry.Tag
			}
			guid := board.Platform + ":" + entry.Title
			if entry.URL != "" {
				guid = board.Platform + ":" + entry.URL
			}
			items = append(items, item{
				Title: entry.Title, Link: link, GUID: guid,
				Description: description,
				PubDate: snapshot.GeneratedAt.Format(time.RFC1123Z),
			})
		}
	}

	doc := rssDocument{
		Version: "2.0",
		Channel: channel{
			Title: title + " - 热搜订阅",
			Link: baseURL + "/latest.json",
			Description: title + "实时热搜。由 hot-search-crawler 自动抓取生成。",
			Language: "zh-cn",
			LastBuildDate: snapshot.GeneratedAt.Format(time.RFC1123Z),
			Items: items,
		},
	}
	data, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal RSS: %w", err)
	}
	return append([]byte(xml.Header), data...), nil
}

// WriteFeeds writes one combined feed and one feed per platform.
func WriteFeeds(dir string, snapshot crawl.Snapshot, baseURL string) error {
	feeds := []struct {
		filename string
		platform string
	}{{"rss.xml", ""}}
	for _, board := range snapshot.Boards {
		feeds = append(feeds, struct {
			filename string
			platform string
		}{board.Platform + ".xml", board.Platform})
	}
	for _, feed := range feeds {
		data, err := Generate(snapshot, feed.platform, baseURL)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, feed.filename)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return nil
}

func platformName(snapshot crawl.Snapshot, id string) string {
	for _, board := range snapshot.Boards {
		if board.Platform == id {
			return board.Name
		}
	}
	return ""
}
