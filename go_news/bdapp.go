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

const bdappBaseURL = "https://bandaoapi.bandaoapp.com/bandaoCircleController/getReportersSendNews"
const bdappSearchURL = "https://bandaoapi.bandaoapp.com/news/selectNews"

var bdappHeaders = map[string]string{
	"User-Agent":      "okhttp/4.2.0",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/json; charset=utf-8",
	"token":           "",
}

type BDAppPayload struct {
	DeviceType   string `json:"deviceType"`
	ScreenWidth  int    `json:"screenWidth"`
	ScreenHeight int    `json:"screenHeight"`
	Sign         string `json:"sign"`
	PageSize     string `json:"pageSize"`
	ReportersID  string `json:"reportersId"`
	DeviceID     string `json:"deviceId"`
	VersionCode  string `json:"versionCode"`
	OSVersion    string `json:"osVersion"`
	DevcieModel  string `json:"devcieModel"` // 注意：原拼写错误，保留
	ChannelName  string `json:"channelName"`
	Time         string `json:"time"`
	Page         string `json:"page"`
}

type BDAppSearchPayload struct {
	DeviceType   string `json:"deviceType"`
	ScreenWidth  int    `json:"screenWidth"`
	OSVersion    string `json:"osVersion"`
	ScreenHeight int    `json:"screenHeight"`
	DevcieModel  string `json:"devcieModel"`
	Sign         string `json:"sign"`
	ChannelName  string `json:"channelName"`
	Time         string `json:"time"`
	Page         string `json:"page"`
	Keyword      string `json:"keyword"`
	DeviceID     string `json:"deviceId"`
	VersionCode  string `json:"versionCode"`
}

type BDAppItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"share_url"`
}

type BDAppResponse struct {
	Code   int        `json:"code"`
	Result []BDAppItem `json:"result"`
}

// getBDAppReporterNews 通用函数获取半岛新闻记者新闻
func getBDAppReporterNews(reportersID, sign, timestamp string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := BDAppPayload{
		DeviceType:   "Android",
		ScreenWidth:  1080,
		ScreenHeight: 2276,
		Sign:         sign,
		PageSize:     "20",
		ReportersID:  reportersID,
		DeviceID:     "dfb47792-d3f3-4557-8b34-dd0034995482",
		VersionCode:  "825",
		OSVersion:    "13",
		DevcieModel:  "M2012K11AC",
		ChannelName:  "xiaomi",
		Time:         timestamp,
		Page:         "1",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", bdappBaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range bdappHeaders {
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

	var result BDAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Code != 200 {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %d", result.Code)}, time.Since(startTime)
	}

	if len(result.Result) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Result[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}

// GetLatestBDAppReporter 获取半岛新闻记者1最新新闻
func GetLatestBDAppReporter() (*NewsResult, time.Duration) {
	return getBDAppReporterNews("361647708014120960", "da23e13981128df74ab896647ff9e0eb", "1765349533")
}

// GetLatestBDAppReporter1 获取半岛新闻记者2最新新闻
func GetLatestBDAppReporter1() (*NewsResult, time.Duration) {
	return getBDAppReporterNews("34505", "2e1c64577beb09a66ce16b44a680563d", "1765350325")
}

// GetLatestBDAppShiping 获取半岛时评最新新闻
func GetLatestBDAppShiping() (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := BDAppSearchPayload{
		DeviceType:   "Android",
		ScreenWidth:  1080,
		OSVersion:    "13",
		ScreenHeight: 2276,
		DevcieModel:  "M2012K11AC",
		Sign:         "252f1fdc582517db6053545356cf10b9",
		ChannelName:  "xiaomi",
		Time:         "1765521608",
		Page:         "1",
		Keyword:      "半岛时评",
		DeviceID:     "dfb47792-d3f3-4557-8b34-dd0034995482",
		VersionCode:  "825",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", bdappSearchURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range bdappHeaders {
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

	var result BDAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Code != 200 && result.Code != 0 {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %d", result.Code)}, time.Since(startTime)
	}

	if len(result.Result) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Result[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}







