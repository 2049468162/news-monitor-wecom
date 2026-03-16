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

const ahappBaseURL = "https://appif.ahnews.com.cn/app_if/getArticlesNew"

var ahappHeaders = map[string]string{
	"User-Agent":      "Dart/3.1 (dart:io)",
	"Accept-Encoding": "gzip",
}

type AHAppItem struct {
	Title   string `json:"title"`
	ShareURL string `json:"shareUrl"`
	HTMLURL string `json:"htmlUrl"`
	URL     string `json:"url"`
}

type AHAppResponse struct {
	Data struct {
		List []AHAppItem `json:"list"`
	} `json:"data"`
}

// getAHAppColumn 通用函数获取安徽新闻指定栏目
func getAHAppColumn(index int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("columnId", "4307")
	params.Set("lastFileId", "0")
	params.Set("page", "0")
	params.Set("adv", "1")
	params.Set("typeScreen", "0")
	params.Set("subColId", "4307")
	params.Set("posionColumnID", "0")
	params.Set("appVersion", "android2.4.1")
	params.Set("curVersions", "2")
	params.Set("appID", "1")
	params.Set("siteId", "3")
	params.Set("longitude", "0.0")
	params.Set("latitude", "0.0")
	params.Set("location", "")
	params.Set("device", "64665896aa0dda71")
	params.Set("deviceInfo", "android13")
	params.Set("timestamp", "1763429947942")
	params.Set("random", "329885")
	params.Set("signature", "63f4a79625953100ed63f7895561dea6227f5dde767d847852c2e060742e4243")

	reqURL, err := url.Parse(ahappBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range ahappHeaders {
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

	var result AHAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) <= index {
		return &NewsResult{Error: fmt.Errorf("列表长度不足")}, time.Since(startTime)
	}

	item := newsList[index]
	// 尝试多个可能的URL字段
	newsURL := item.ShareURL
	if newsURL == "" {
		newsURL = item.HTMLURL
	}
	if newsURL == "" {
		newsURL = item.URL
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestAHApp4307 获取安徽新闻4307栏目最新一条
func GetLatestAHApp4307() (*NewsResult, time.Duration) {
	return getAHAppColumn(0)
}

// GetLatestAHApp43071 获取安徽新闻4307栏目第二条
func GetLatestAHApp43071() (*NewsResult, time.Duration) {
	return getAHAppColumn(1)
}







