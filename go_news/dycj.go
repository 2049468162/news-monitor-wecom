package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const dycjAPIURL = "https://appcdn.yicai.com/handler/app/GetNewsListByChannelId.ashx?cid=48&pagesize=27&page=1&check=7d9a0696b80715e0432b265d4e984d18&chaintype=1"

var dycjHeaders = map[string]string{
	"User-Agent":      "okhttp/3.12.0",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
}

type DYCJItem struct {
	NewsTitle  string `json:"NewsTitle"`
	ShareURL   string `json:"ShareUrl"`
	CreateDate string `json:"CreateDate"`
}

// GetLatestDYCJ 获取第一财经"壹快评"频道最新一条新闻
func GetLatestDYCJ() (*NewsResult, time.Duration) {
	startTime := time.Now()

	req, err := http.NewRequest("GET", dycjAPIURL, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dycjHeaders {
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

	var newsList []DYCJItem
	if err := json.Unmarshal(body, &newsList); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	// 找到最新的文章（按CreateDate排序）
	latestItem := newsList[0]
	latestTime := latestItem.CreateDate
	for _, item := range newsList {
		if item.CreateDate > latestTime {
			latestItem = item
			latestTime = item.CreateDate
		}
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: latestItem.NewsTitle,
		URL:   latestItem.ShareURL,
		Error: nil,
	}, elapsed
}

// GetLatestDYCJSY 获取第一财经"壹快评"频道最新一条新闻（另一个API）
func GetLatestDYCJSY() (*NewsResult, time.Duration) {
	startTime := time.Now()

	req, err := http.NewRequest("GET", dycjAPIURL, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dycjHeaders {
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

	var newsList []DYCJItem
	if err := json.Unmarshal(body, &newsList); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	latestItem := newsList[0]
	latestTime := latestItem.CreateDate
	for _, item := range newsList {
		if item.CreateDate > latestTime {
			latestItem = item
			latestTime = item.CreateDate
		}
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: latestItem.NewsTitle,
		URL:   latestItem.ShareURL,
		Error: nil,
	}, elapsed
}
