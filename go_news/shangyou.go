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

const shangyouBaseURL = "https://newsapi.cqcb.com/v1/column/list"

var shangyouHeaders = map[string]string{
	"User-Agent":      "Mozilla/5.0 (Linux; Android 12; 2211133C Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Mobile Safari/537.36; HFWSH /SHANGYOU_UIWebView;version4.5;kudou/android",
	"Accept-Encoding": "gzip",
	"clientos":        "Android",
	"brand":           "Xiaomi 2211133C",
	"appversion":      "7.3.1",
	"authorization":   "",
	"os":              "Android 12",
	"appversioncode":  "7310",
	"appkey":          "c189849516451cd3c386e71bc655853d",
	"imei":            "65ff898e377b9a02373d99ecf55b4f12",
	"udid":            "6907cb1d64ef1a32f658c2bfbaac59cf",
	"devicetoken":     "Am84miLNxNUNRPKbGUPALVzMiAqLpA7N6eWLI0irkDsk",
}

type ShangyouNewsItem struct {
	Data struct {
		Title     string `json:"title"`
		TargetURL string `json:"targetUrl"`
	} `json:"data"`
}

type ShangyouResponse struct {
	Data struct {
		NewsList []ShangyouNewsItem `json:"newslist"`
	} `json:"data"`
}

// getShangyouColumn 通用函数获取上游新闻指定栏目
func getShangyouColumn(columnID int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("columnId", fmt.Sprintf("%d", columnID))
	params.Set("page", "1")
	params.Set("signature", "3cbdce326448598302f895a5f804b0e8")
	params.Set("timestamp", "1765251435669")

	reqURL, err := url.Parse(shangyouBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range shangyouHeaders {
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

	var result ShangyouResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.NewsList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Data.Title,
		URL:   item.Data.TargetURL,
		Error: nil,
	}, elapsed
}

// GetLatestShangyouCQCB 获取重庆晨报栏目7749最新新闻
func GetLatestShangyouCQCB() (*NewsResult, time.Duration) {
	return getShangyouColumn(7749)
}

// GetLatestShangyouCQCB1 获取重庆晨报栏目7752最新新闻
func GetLatestShangyouCQCB1() (*NewsResult, time.Duration) {
	return getShangyouColumn(7752)
}







