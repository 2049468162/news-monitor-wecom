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

var caixinHeaders = map[string]string{
	"User-Agent":      "CaixinV5/8.4.9/caixin(Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36)",
	"Accept-Encoding": "gzip",
	"cache-control":  "no-cache",
}

type CaixinItem struct {
	Title   string `json:"title"`
	WebURL  string `json:"web_url"`
}

type CaixinResponse struct {
	Data struct {
		List []CaixinItem `json:"list"`
	} `json:"data"`
}

// getCaixinChannel 通用函数获取财新指定频道
func getCaixinChannel(channelID string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	url := fmt.Sprintf("https://mappv5.caixin.com/channelv5/list_%s_20_1.json", channelID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	for k, v := range caixinHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d | URL: %s", resp.StatusCode, url)}, time.Since(startTime)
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
		return &NewsResult{Error: fmt.Errorf("读取响应失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	var result CaixinResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空 | URL: %s", url)}, time.Since(startTime)
	}

	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.WebURL,
		Error: nil,
	}, elapsed
}

// GetLatestCaixinGd 获取财新观点
func GetLatestCaixinGd() (*NewsResult, time.Duration) {
	return getCaixinChannel("10")
}

// GetLatestCaixinZj 获取财新专栏
func GetLatestCaixinZj() (*NewsResult, time.Duration) {
	return getCaixinChannel("6")
}

// GetLatestCaixinJr 获取财新金融
func GetLatestCaixinJr() (*NewsResult, time.Duration) {
	return getCaixinChannel("7")
}

// GetLatestCaixinMs 获取财新民生
func GetLatestCaixinMs() (*NewsResult, time.Duration) {
	return getCaixinChannel("8")
}

// GetLatestCaixinSj 获取财新数据
func GetLatestCaixinSj() (*NewsResult, time.Duration) {
	return getCaixinChannel("9")
}

// GetLatestCaixinJk 获取财新健康
func GetLatestCaixinJk() (*NewsResult, time.Duration) {
	return getCaixinChannel("11")
}

// GetLatestCaixinHk 获取财新宏观
func GetLatestCaixinHk() (*NewsResult, time.Duration) {
	return getCaixinChannel("246")
}

// GetLatestCaixinKj 获取财新科技
func GetLatestCaixinKj() (*NewsResult, time.Duration) {
	return getCaixinChannel("307")
}

// GetLatestCaixinSy 获取财新商业（特殊处理：使用index_page_v5接口）
func GetLatestCaixinSy() (*NewsResult, time.Duration) {
	startTime := time.Now()

	url := "https://mappv5.caixin.com/index_page_v5/index_page_1.json"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	for k, v := range caixinHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d | URL: %s", resp.StatusCode, url)}, time.Since(startTime)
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
		return &NewsResult{Error: fmt.Errorf("读取响应失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	var result CaixinResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v | URL: %s", err, url)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空 | URL: %s", url)}, time.Since(startTime)
	}

	// 商业频道需要找到最新的文章（按time字段排序，但这里简化处理，取第一条）
	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.WebURL,
		Error: nil,
	}, elapsed
}







