package rss

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/solarhell/hot-search-crawler/internal/crawl"
	"github.com/solarhell/hot-search-crawler/internal/source"
)

func TestGenerateWeiboFeed(t *testing.T) {
	snapshot := crawl.Snapshot{
		GeneratedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		Boards: []crawl.Board{
			{Platform: "weibo", Name: "微博", OK: true, Items: []source.Item{
				{Rank: 1, Title: "测试 & 热搜", URL: "https://s.weibo.com/weibo?q=test", Hot: 12345, Tag: "新"},
			}},
			{Platform: "douyin", Name: "抖音", OK: true, Items: []source.Item{
				{Rank: 1, Title: "另一个热搜", URL: "https://douyin.com/search/test"},
			}},
		},
	}

	data, err := Generate(snapshot, "weibo", "https://example.github.io/feed")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "测试 &amp; 热搜") {
		t.Fatalf("XML text was not escaped: %s", data)
	}
	var doc rssDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("invalid RSS XML: %v", err)
	}
	if doc.Version != "2.0" || len(doc.Channel.Items) != 1 {
		t.Fatalf("unexpected feed: version=%s items=%d", doc.Version, len(doc.Channel.Items))
	}
	if doc.Channel.Items[0].Title != "测试 & 热搜" {
		t.Fatalf("unexpected title: %q", doc.Channel.Items[0].Title)
	}
}
