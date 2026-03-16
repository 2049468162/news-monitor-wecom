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

const dxxwBaseURL = "https://pubmod.hntv.tv/plugins-config/appconfig/contentSidepageV2"

var dxxwHeaders = map[string]string{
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

type DXXWArticle struct {
	Title    string `json:"title"`
	ShareURL string `json:"shareUrl"`
}

type DXXWResult struct {
	Articles []DXXWArticle `json:"articles"`
}

type DXXWResponse struct {
	Result []DXXWResult `json:"result"`
}

// getDXXWNews 通用函数获取大皖新闻
func getDXXWNews(resultIndex int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("onLine", "1")
	params.Set("pageNo", "1")
	params.Set("pageSize", "100")
	params.Set("sliderType", "18")
	params.Set("tenantId", "1")

	reqURL, err := url.Parse(dxxwBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dxxwHeaders {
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

	var result DXXWResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(result.Result) <= resultIndex {
		return &NewsResult{Error: fmt.Errorf("结果列表长度不足")}, time.Since(startTime)
	}

	articles := result.Result[resultIndex].Articles
	if len(articles) == 0 {
		return &NewsResult{Error: fmt.Errorf("文章列表为空")}, time.Since(startTime)
	}

	item := articles[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}

// GetLatestDXXWFP 获取大皖新闻时评
func GetLatestDXXWFP() (*NewsResult, time.Duration) {
	return getDXXWNews(0)
}

// GetLatestDXXWZT 获取大皖新闻专题
func GetLatestDXXWZT() (*NewsResult, time.Duration) {
	return getDXXWNews(1)
}







