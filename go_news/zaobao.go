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

const zaobaoNSDDURL = "https://nsdd.zaobao.com/appapi/feed/section/zb/News/China"
const zaobaoJSURL = "https://nsdd.zaobao.com/appapi/feed/section/zb/Realtime/China"

var zaobaoHeaders = map[string]string{
	"User-Agent":            "Zaobao (Linux; Android 12; NCO-AL00 Build/V417IR release-keys; 1080x1920; x86_64) version/4.4.8 Language/zh-CN",
	"Connection":            "Keep-Alive",
	"Accept-Encoding":       "gzip",
	"Cache-Control":         "public, max-age=2592000",
	"__retry_request_tag__": "false",
	"X-Sign-Timestamp":      "2025-09-03T03:21:51",
	"X-Sign-Nonce":          "781WS601",
	"X-Sign-Signature":      "b7411a67d31e3e6becb6f51904b31a8551d873965a2136e4a173c0d24c3f2eeb",
	"X-Sign-App-id":         "android-app",
	"x-user-ssid":           "ad32e1cd-5f2a-4af5-a224-8bc7e66bf151",
	"If-Modified-Since":     "Wed, 03 Sep 2025 03:18:30 GMT",
}

type ZaobaoItem struct {
	Item struct {
		ArticleData struct {
			Headline string `json:"headline"`
			URL      string `json:"url"`
		} `json:"articleData"`
	} `json:"item"`
}

type ZaobaoResponse struct {
	Data []ZaobaoItem `json:"data"`
}

// getZaobaoNews 通用函数获取联合早报新闻
func getZaobaoNews(apiURL string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("page", "1")
	params.Set("platform", "Android")
	params.Set("version", "4.4.8")
	params.Set("apiVersion", "1.2")

	reqURL, err := url.Parse(apiURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range zaobaoHeaders {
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

	var result ZaobaoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(result.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Data[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Item.ArticleData.Headline,
		URL:   item.Item.ArticleData.URL,
		Error: nil,
	}, elapsed
}

// GetLatestZaobaoNSDD 获取联合早报NSDD频道
func GetLatestZaobaoNSDD() (*NewsResult, time.Duration) {
	return getZaobaoNews(zaobaoNSDDURL)
}

// GetLatestZaobaoJS 获取联合早报JS频道
func GetLatestZaobaoJS() (*NewsResult, time.Duration) {
	return getZaobaoNews(zaobaoJSURL)
}







