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

const cgappBaseURL = "https://cbgcapi.scol.com.cn/getList"

var cgappHeaders = map[string]string{
	"User-Agent":      "covermedia-android",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/x-www-form-urlencoded",
	"tenantId":        "0",
	"fmio_token":      "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJ1aWQiOiI4OCIsInVuYW1lIjoicm10X2NiZ2MiLCJhcHBLZXkiOiJvYzdsVWg2dTVZU20yNW0iLCJhcHBTZWNyZXQiOiJhVFRxYUx3S2ZCVE4wa3IiLCJpYXQiOjE1OTUzMTkzNDV9.g-iLj5goj8NQVi1PykwqZ9J5FEeivA3pj6K6aU9_Z0k",
	"fmio_appid":      "rmt_cbgc",
}

type CGAppPayload struct {
	OperationType int    `json:"operation_type"`
	City          string `json:"city"`
	Position      string `json:"position"`
	Page          int    `json:"page"`
	ChannelType   int    `json:"channel_type"`
	ChannelID     int    `json:"channel_id"`
	PageSize      int    `json:"page_size"`
}

type CGAppItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"share_url"`
	URL      string `json:"url"`
}

type CGAppResponse struct {
	Data struct {
		List []CGAppItem `json:"list"`
	} `json:"data"`
}

// GetLatestCGApp 获取川观新闻channel_id=692最新新闻
func GetLatestCGApp() (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := CGAppPayload{
		OperationType: 0,
		City:          "",
		Position:      "",
		Page:          1,
		ChannelType:   4,
		ChannelID:     692,
		PageSize:      20,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	data := url.Values{}
	data.Set("switch_suggest", "1")
	data.Set("data", string(jsonPayload))
	data.Set("vno", "12.0.3")
	data.Set("sign", "6F63D90BBB9853F0931912BC9D1220E2")
	data.Set("channel", "xiaomi_155")
	data.Set("client", "android")
	data.Set("teen_mode", "0")
	data.Set("app_vno", "12.0.3")
	data.Set("deviceid", "e67281f3-c044-3f02-922d-f5b991879f54-BOAF")
	data.Set("account", "82f357f4-2893-45be-9db1-00392c3110a0")
	data.Set("timestamp", "1763972347458")
	data.Set("token", "")

	req, err := http.NewRequest("POST", cgappBaseURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v | URL: %s", err, cgappBaseURL)}, time.Since(startTime)
	}

	for k, v := range cgappHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v | URL: %s", err, cgappBaseURL)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d | URL: %s", resp.StatusCode, cgappBaseURL)}, time.Since(startTime)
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

	var result CGAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是token/sign过期，需要重新抓包更新） | URL: %s", cgappBaseURL)}, time.Since(startTime)
	}

	item := newsList[0]
	newsURL := item.ShareURL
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







