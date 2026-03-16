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

const fmBaseURL = "https://api.thecover.cn/getSubject"

var fmHeaders = map[string]string{
	"User-Agent":      "covermedia-android",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/x-www-form-urlencoded",
	"tenantId":        "0",
	"fmio_token":      "",
	"fmio_appid":      "",
}

type FMItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"share_url"`
	URL      string `json:"url"`
}

type FMResponse struct {
	Status int `json:"status"`
	Data   struct {
		List []FMItem `json:"list"`
	} `json:"data"`
}

// GetLatestFM 获取封面新闻subject_id=8749最新文章
func GetLatestFM() (*NewsResult, time.Duration) {
	startTime := time.Now()

	data := url.Values{}
	data.Set("switch_suggest", "1")
	data.Set("data", `{"subject_id":8749,"page":1,"channel_type":5,"page_size":20}`)
	data.Set("vno", "11.2.0")
	data.Set("sign", "995D0A7752680AF14012EA508051A36F")
	data.Set("channel", "xiaomiyingyongzhongxin_155")
	data.Set("client", "android")
	data.Set("teen_mode", "0")
	data.Set("app_vno", "11.2.0")
	data.Set("deviceid", "03042b83-575e-333e-a45b-2023bf9ec824-DSQD")
	data.Set("account", "f7e56551-3b6e-4e30-84c8-210b6b1000a4")
	data.Set("timestamp", "1765338262010")
	data.Set("token", "")

	req, err := http.NewRequest("POST", fmBaseURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v | URL: %s", err, fmBaseURL)}, time.Since(startTime)
	}

	for k, v := range fmHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v | URL: %s", err, fmBaseURL)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d | URL: %s", resp.StatusCode, fmBaseURL)}, time.Since(startTime)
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

	var result FMResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Status != 200 {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %d（可能是sign/token过期，需要重新抓包更新）", result.Status)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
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







