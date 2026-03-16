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

const mrjjBaseURL = "https://apiv2.nbd.com.cn/article_lists/column_article_lists.json"

var mrjjHeaders = map[string]string{
	"User-Agent":      "okhttp/4.3.0",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Authorization":   "",
}

type MRJJItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"share_url"`
}

type MRJJResponse struct {
	StatusCode int       `json:"status_code"`
	Data       []MRJJItem `json:"data"`
}

// GetLatestMRJJReping 获取每日经济新闻「每经热评」栏目最新文章
func GetLatestMRJJReping() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("column_id", "1072")
	params.Set("app_key", "ae1bd0a8b32505a86c0b20187f5093ec")
	params.Set("app_version_name", "8.0.12")
	params.Set("timestamp", "1765354048")
	params.Set("uuid", "DDA22E166C2841C447D38DCB84A224B1")
	params.Set("jid", "78ec90dd4a45c74d3b6a1a23f52d4939")
	params.Set("td", "13d1d88faa8b4d180089800e2523c92838")
	params.Set("channel", "nbd_apk")

	reqURL, err := url.Parse(mrjjBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range mrjjHeaders {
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

	var result MRJJResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.StatusCode != 1 {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %d", result.StatusCode)}, time.Since(startTime)
	}

	if len(result.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Data[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}







