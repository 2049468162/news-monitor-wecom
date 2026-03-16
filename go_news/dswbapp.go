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

const dswbappBaseURL = "https://api-ndapp.oeeee.com/friends.php?m=Zone&a=SpaceDoclist&uid=1812&type=doc"

var dswbappHeaders = map[string]string{
	"User-Agent":         "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36",
	"Connection":         "Keep-Alive",
	"Accept-Encoding":    "gzip",
	"Content-Type":       "application/x-www-form-urlencoded",
	"Nvideo-Device-Type": "app",
	"platform":           "YW5kcm9pZA==",
	"version":            "MTEuNC4w",
	"deviceId":           "ZGUyNGY5ZWUxMGI2Nzc4MQ==",
}

type DSWBAppItem struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type DSWBAppResponse struct {
	Errcode int         `json:"errcode"`
	Data    []DSWBAppItem `json:"data"`
}

// GetLatestDSWBApp 获取南方都市报最新新闻
func GetLatestDSWBApp() (*NewsResult, time.Duration) {
	startTime := time.Now()

	data := url.Values{}
	data.Set("city", "广州")
	data.Set("page", "1")
	data.Set("pageversion", "")
	data.Set("pictheme", "0")
	data.Set("is_downturn", "1")
	data.Set("packageName", "com.nandu")
	data.Set("appName", "南方都市报")
	data.Set("appVersion", "11.4.0")
	data.Set("networkStatus", "WIFI")
	data.Set("networkProvider", "unknown")
	data.Set("OS", "os_android")
	data.Set("osVersion", "13")
	data.Set("imeio", "aTkd/2gzMJAsUDHK49uSmw==")
	data.Set("userAgent", "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36")
	data.Set("adFlag", "VMaker")
	data.Set("token", "")
	data.Set("version", "11.4.0")
	data.Set("build", "release")
	data.Set("platform", "android")
	data.Set("vchannel", "xiaomi")
	data.Set("pushId", "e95468fca86bee85b327c4ed69131198")
	data.Set("pushSrc", "getui")

	req, err := http.NewRequest("POST", dswbappBaseURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dswbappHeaders {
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

	var result DSWBAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Errcode != 0 {
		return &NewsResult{Error: fmt.Errorf("API返回错误: errcode=%d", result.Errcode)}, time.Since(startTime)
	}

	if len(result.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Data[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.URL,
		Error: nil,
	}, elapsed
}







