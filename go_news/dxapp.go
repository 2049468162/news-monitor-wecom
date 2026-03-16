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

const dxappBaseURL = "https://pubmod.hntv.tv/mobile/cms/articles"

var dxappHeaders = map[string]string{
	"User-Agent":      "Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36",
	"Accept":          "application/json, text/plain, */*",
	"Accept-Encoding": "gzip, deflate",
	"Pragma":          "no-cache",
	"Cache-Control":   "no-cache",
	"Origin":          "https://static.hntv.tv",
	"X-Requested-With": "com.hnr.dxxw",
	"Sec-Fetch-Site":  "same-site",
	"Sec-Fetch-Mode":  "cors",
	"Sec-Fetch-Dest":  "empty",
	"Referer":         "https://static.hntv.tv/",
	"Accept-Language": "zh-CN,zh;q=0.9,en-US;q=0.8,en;q=0.7",
}

type DXAppItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"shareUrl"`
}

type DXAppResponse struct {
	Result struct {
		Content []DXAppItem `json:"content"`
	} `json:"result"`
}

// GetLatestDXApp 获取大湘新闻（河南广电）指定频道最新新闻
func GetLatestDXApp() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("pageNo", "1")
	params.Set("pageSize", "6")
	params.Set("channelId", "1937433278649556994")

	reqURL, err := url.Parse(dxappBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dxappHeaders {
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

	var result DXAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	contentList := result.Result.Content
	if len(contentList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := contentList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}







