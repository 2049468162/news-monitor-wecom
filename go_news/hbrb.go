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

const hbrbBaseURL = "https://hbrbapi.hubeidaily.net/amc/client/searchContentToken"

var hbrbHeaders = map[string]string{
	"User-Agent":      "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"requestTime":     "1765520374885",
	"deviceId":        "aa184de84d720e31edd96e3d31aec816",
	"token":           "4086ab0b2c1d717b40df0e8efa981dea",
	"reqdeviceid":     "a7842e75e2e041d3a8db8aabd1070f3f",
	"reqsign":         "AqqWqYjcKb/kNabkL/zNqhp05r+Hvosslzl9ypB48yfEZYIA9NktW0MDGeV+QhlaYXi9FsRpXuP5pnlSyN4aTcW4c5PorgvSF9oePZ48cTutaeuhYrDBYiIGnFYQ2u0LFr0GMeFI+z6nrfiqTjg7V3pMzC/R3xfURoFCqF8ttKkJtemodpHg3YI5bJm0szR4Q2gYXuh27D0kpl8QZGRBK3lvsG8nWZGBQbZzpydaGQS/m/JNgdkOWfYAuTMS3KWsVFs+PTpILMhi2Z12g7NTRGMRCpxtlV0/zk26zLtIshY3GQM03mvJHCNLbQwxSq9b0koR/JOVdfN36huvhKQi4w==",
	"Cookie":          `$Version="1"; acw_tc="1a193f8a17655203248665009e2140dbf16fe1eb1f4e43f30e5fe3c187b67a";$Path="/";$Domain="hbrbapi.hubeidaily.net"`,
}

type HBRBItem struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	ShareURL string `json:"shareUrl"`
	Link     string `json:"link"`
}

type HBRBResponse struct {
	Suc  int `json:"suc"`
	Data struct {
		List []HBRBItem `json:"list"`
	} `json:"data"`
}

// GetLatestHBRBDonghuKuaiyu 获取湖北日报「东湖快语」最新文章
func GetLatestHBRBDonghuKuaiyu() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("word", "东湖快语")
	params.Set("token", "0b666e2af67e1529252c3cc94133c837")
	params.Set("requestTime", "1765520374885")
	params.Set("fromFlag", "0")
	params.Set("nodeCode", "ecdc5307-888e-4322-8817-f04bd81a7e82")
	params.Set("pageNo", "0")
	params.Set("pageSize", "20")

	reqURL, err := url.Parse(hbrbBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	requestURL := reqURL.String()
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v | URL: %s", err, requestURL)}, time.Since(startTime)
	}

	for k, v := range hbrbHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v | URL: %s", err, requestURL)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("HTTP错误: %d | URL: %s", resp.StatusCode, requestURL)}, time.Since(startTime)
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

	var result HBRBResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Suc != 1 {
		return &NewsResult{Error: fmt.Errorf("API返回失败: suc=%d（可能是token/sign过期，需要重新抓包更新）", result.Suc)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := newsList[0]
	// 尝试多个可能的URL字段
	newsURL := item.URL
	if newsURL == "" {
		newsURL = item.ShareURL
	}
	if newsURL == "" {
		newsURL = item.Link
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}







