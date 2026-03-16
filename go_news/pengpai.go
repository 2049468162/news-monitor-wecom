package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const pengpaiBaseURL = "https://app.thepaper.cn/appapi/contentapi/nodeCont/app/node/getContList"

var pengpaiHeaders = map[string]string{
	"User-Agent":      "okhttp/3.14.9",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/json; charset=utf-8",
	"wd-version":      "11.0.4",
	"wd-version-code": "11040",
	"os":              "Android",
	"wd-ua":           url.QueryEscape("Dalvik/2.1.0 (Linux; U; Android 12; 2211133C Build/536e0e2.1) 澎湃新闻/11.0.4"),
	"wd-token":        "",
	"paper-device-id": "6A64C262A225E7AE03526CC5D1E5A40E",
	"build_id":        "1",
	"wd-channel":      "RY01",
	"update_mark":     "1758244361.596666885",
	"userid":          "",
	"network":         "1",
	"sdk_int":         "32",
	"gps-location":    "",
	"wd-uuid":         "6A64C262A225E7AE03526CC5D1E5A40E",
	"boot_mark":       "34b18dbd-29c8-4417-ac2c-06e46d175e90",
	"osv":             "32",
	"wd-system":       "12",
	"package_name":    "com.wondertek.paper",
	"wd-resolution":   "1080*1920",
	"paper-client-type": "04",
	"wd-client-type":  "04",
	"thepaper-timestamp": "1758244919430",
	"thepaper-sign":   "FA45A89634D77F0983FF031748F07FD0",
	"piccardmode":     "3",
}

type PengpaiPayload struct {
	NodeID string `json:"nodeId"`
}

type PengpaiItem struct {
	ContID string `json:"contId"`
	Name   string `json:"name"`
}

type PengpaiResponse struct {
	Data struct {
		PageInfo struct {
			List []PengpaiItem `json:"list"`
		} `json:"pageInfo"`
	} `json:"data"`
}

// getPengpaiNews 通用函数获取澎湃新闻
func getPengpaiNews(nodeID string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := PengpaiPayload{NodeID: nodeID}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", pengpaiBaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range pengpaiHeaders {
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

	var result PengpaiResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.PageInfo.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	news := newsList[0]
	newsURL := fmt.Sprintf("https://m.thepaper.cn/newsDetail_forward_%s", news.ContID)

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: news.Name,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestPengpaiShelun 获取澎湃新闻时论
func GetLatestPengpaiShelun() (*NewsResult, time.Duration) {
	return getPengpaiNews("25444")
}

// GetLatestPengpaiZgzk 获取澎湃新闻中国政库
func GetLatestPengpaiZgzk() (*NewsResult, time.Duration) {
	return getPengpaiNews("25462")
}

// GetLatestPengpaiPppl 获取澎湃新闻澎湃评论
func GetLatestPengpaiPppl() (*NewsResult, time.Duration) {
	return getPengpaiNews("27224")
}

// GetLatestPengpaiZcjzs 获取澎湃新闻政知
func GetLatestPengpaiZcjzs() (*NewsResult, time.Duration) {
	return getPengpaiNews("25491")
}

// GetLatestPengpaiJjj 获取澎湃新闻经济观察
func GetLatestPengpaiJjj() (*NewsResult, time.Duration) {
	return getPengpaiNews("25487")
}

