package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const bjnewsBaseURL = "https://api.bjnews.com.cn/api/v101/news/column_news.php"

var bjnewsHeaders = map[string]string{
	"User-Agent":      "TheBeijingNewsApp/5.5.0 (Android 13; Redmi M2012K11AC)",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"url_name":        "base",
	"x-client-id":     "bdf0f2e7e3069ac4",
	"version":         "v219",
	"channel":         "bjnews_app",
}

type BJNewsItem struct {
	Row struct {
		Title string `json:"title"`
		UUID  string `json:"uuid"`
	} `json:"row"`
}

type BJNewsResponse struct {
	Data []BJNewsItem `json:"data"`
}

// getBJNewsColumn 通用函数获取新京报指定栏目
func getBJNewsColumn(columnID string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("page", "1")
	params.Set("column_id", columnID)
	params.Set("time", "1763359959")
	params.Set("sign", "e7e606d1f5ca35787e34535c35861379")

	reqURL, err := url.Parse(bjnewsBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range bjnewsHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v", err)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d", resp.StatusCode)}, time.Since(startTime)
	}

	// 读取响应体（支持gzip解压）
	var reader io.Reader = resp.Body
	
	// 检查Content-Encoding，如果是gzip则解压
	contentEncoding := resp.Header.Get("Content-Encoding")
	if strings.Contains(strings.ToLower(contentEncoding), "gzip") {
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return &NewsResult{Error: fmt.Errorf("创建gzip解压器失败: %v", err)}, time.Since(startTime)
		}
		defer gzipReader.Close()
		reader = gzipReader
	}
	
	body, err := io.ReadAll(reader)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("读取响应失败: %v", err)}, time.Since(startTime)
	}

	var data BJNewsResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(data.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("未找到文章")}, time.Since(startTime)
	}

	item := data.Data[0]
	newsURL := "https://www.bjnews.com.cn/detail/" + item.Row.UUID + ".html"

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Row.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestBJNewsColumn502 获取新京报栏目502最新一条新闻
func GetLatestBJNewsColumn502() (*NewsResult, time.Duration) {
	return getBJNewsColumn("502")
}

// GetLatestBJNewsColumn501 获取新京报栏目501（社论）最新一条新闻
func GetLatestBJNewsColumn501() (*NewsResult, time.Duration) {
	return getBJNewsColumn("501")
}

// GetLatestBJNewsColumn503 获取新京报栏目503（专栏）最新一条新闻
func GetLatestBJNewsColumn503() (*NewsResult, time.Duration) {
	return getBJNewsColumn("503")
}

