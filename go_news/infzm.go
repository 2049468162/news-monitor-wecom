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

const infzmBaseURL = "https://api.infzm.com/mobile/terms/list"

var infzmHeaders = map[string]string{
	"User-Agent":      "Android_iread_9.1.6",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Length":  "0",
	"Cookie2":         "$Version=1",
	"user-id":         "",
	"Cookie":          "acw_tc=ac11000117654382468942218ef03d4111538240c15b0617570708c2445dbe",
}

type InfzmTarget struct {
	Subject string `json:"subject"`
	ID      json.Number `json:"id"` // 支持number和string两种类型
	SNSShare struct {
		URL string `json:"url"`
	} `json:"sns_share"`
}

type InfzmItem struct {
	Target InfzmTarget `json:"target"`
}

type InfzmResponse struct {
	Code int `json:"code"`
	Data struct {
		List []InfzmItem `json:"list"`
	} `json:"data"`
}

// getInfzmTerm 通用函数获取南方周末指定栏目
func getInfzmTerm(termID string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("format", "json")
	params.Set("machine_id", "51811175c94652ed")
	params.Set("term_id", termID)
	params.Set("version", "9.1.6")
	params.Set("platform", "android")
	params.Set("operator", "operator")
	params.Set("network", "wifi")
	params.Set("system_version", "13")
	params.Set("limit", "20")
	params.Set("model", "M2012K11AC")
	params.Set("page", "1")
	params.Set("device", "Redmi")

	reqURL, err := url.Parse(infzmBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range infzmHeaders {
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

	var result InfzmResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Code != 200 {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %d", result.Code)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := newsList[0].Target
	newsURL := item.SNSShare.URL
	if newsURL == "" {
		// 将json.Number转换为string
		newsURL = fmt.Sprintf("https://www.infzm.com/content/%s", item.ID.String())
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Subject,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestInfzmFangzhou 获取南方周末方舟评论（114）
func GetLatestInfzmFangzhou() (*NewsResult, time.Duration) {
	return getInfzmTerm("114")
}

// GetLatestInfzmFangzhou1 获取南方周末其他栏目（117）
func GetLatestInfzmFangzhou1() (*NewsResult, time.Duration) {
	return getInfzmTerm("117")
}

// GetLatestInfzmFangzhou2 获取南方周末栏目（104）
func GetLatestInfzmFangzhou2() (*NewsResult, time.Duration) {
	return getInfzmTerm("104")
}

// GetLatestInfzmFangzhou3 获取南方周末栏目（100）
func GetLatestInfzmFangzhou3() (*NewsResult, time.Duration) {
	return getInfzmTerm("100")
}

// GetLatestInfzmFangzhou4 获取南方周末栏目（107）
func GetLatestInfzmFangzhou4() (*NewsResult, time.Duration) {
	return getInfzmTerm("107")
}

