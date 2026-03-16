package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const xhsBaseURL = "https://mapi.xinhuaxmt.com/1102/c/youthapi/column/columnnewslist"

var xhsHeaders = map[string]string{
	"User-Agent":        "okhttp/4.9.0",
	"Connection":        "Keep-Alive",
	"Accept-Encoding":   "gzip",
	"Content-Type":      "application/json; charset=UTF-8",
	"Device-Net":        "wifi",
	"Device-Access-Id":  "e00a5f15894345ba84a6978459bb3f45251118110608",
	"Latitude":          "0.0",
	"Timestamp":         "1764576784378",
	"Longitude":         "0.0",
	"Signature":         "7d819cd9164a47582796a12bdc6d14b0b12194c8cb08f8a5ace94cad4894de26",
}

type XHSPayload struct {
	CID      string `json:"cid"`
	CType    int    `json:"ctype"`
	IsPage   bool   `json:"isPage"`
	Source   int    `json:"source"`
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
}

type XHSNewsItem struct {
	Topic         string `json:"topic"`
	Digest        string `json:"digest"`
	DetailURL     string `json:"detailurl"`
	PublishTimeStr string `json:"publishTimeStr"`
}

type XHSResponse struct {
	Data struct {
		NewsList []XHSNewsItem `json:"newsList"`
	} `json:"data"`
}

// getXHSChannel 通用函数获取新华社青年指定频道
func getXHSChannel(cid string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := XHSPayload{
		CID:      cid,
		CType:    1,
		IsPage:   true,
		Source:   0,
		PageNum:  1,
		PageSize: 15,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", xhsBaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range xhsHeaders {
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

	var result XHSResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.NewsList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是签名过期）")}, time.Since(startTime)
	}

	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Topic,
		URL:   item.DetailURL,
		Error: nil,
	}, elapsed
}

// GetLatestXHSYouth 获取新华社青年频道174（第1条）
func GetLatestXHSYouth() (*NewsResult, time.Duration) {
	return getXHSChannel("174")
}

// getXHSChannelByIndex 获取新华社青年指定频道和索引
func getXHSChannelByIndex(cid string, index int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := XHSPayload{
		CID:      cid,
		CType:    1,
		IsPage:   true,
		Source:   0,
		PageNum:  1,
		PageSize: 15,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", xhsBaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range xhsHeaders {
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

	var result XHSResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.NewsList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是签名过期）")}, time.Since(startTime)
	}
	
	// 如果列表长度不足，但列表不为空，返回第一条（降级处理）
	if len(newsList) <= index {
		// 返回第一条，并记录警告
		item := newsList[0]
		elapsed := time.Since(startTime)
		return &NewsResult{
			Title: item.Topic,
			URL:   item.DetailURL,
			Error: nil,
		}, elapsed
	}

	item := newsList[index]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Topic,
		URL:   item.DetailURL,
		Error: nil,
	}, elapsed
}

// GetLatestXHSYouth1 获取新华社青年频道174（第2条）
func GetLatestXHSYouth1() (*NewsResult, time.Duration) {
	return getXHSChannelByIndex("174", 1)
}

// GetLatestXHSYouth2 获取新华社青年频道174（第3条）
func GetLatestXHSYouth2() (*NewsResult, time.Duration) {
	return getXHSChannelByIndex("174", 2)
}

// GetLatestXHSYouth3 获取新华社青年频道174（第4条）
func GetLatestXHSYouth3() (*NewsResult, time.Duration) {
	return getXHSChannelByIndex("174", 3)
}

// GetLatestXHSYouth4 获取新华社青年频道174（第5条）
func GetLatestXHSYouth4() (*NewsResult, time.Duration) {
	return getXHSChannelByIndex("174", 4)
}

