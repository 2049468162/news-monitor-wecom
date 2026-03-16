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

const xjbBaseURL = "https://api.bjnews.com.cn/api/v101/news/column_news.php"

var xjbHeaders = map[string]string{
	"User-Agent":      "okhttp/4.5.0",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"url_name":        "base",
	"x-client-id":     "572c81b413a44847",
	"auth-token":       "35FN1ljpyLgWcLAFDn0wt7d0VAde+KXymsNNNR7upVgg5t8IY6XSy5717Re+eCb81sOaa11M6IPA5fApD0Ij+XjbSLvfiy3v7IemHFaUfsEpCgAyX3XHyc3Eix6N6VPDWWiOXZwqzIxudwTwQNN7vo2KAfks3JvlDQjDE9vRKUZ00gb4v3CdfQ/RI83c1G3IJAbyPC8LYdZHf9YqO1thjmi/0vaq+DLkyZf0wcM13ap1tPTs3lCZXnxZD/LVhdt3",
	"version":         "v218",
	"channel":         "bjnews_app",
}

type XJBRow struct {
	Title string `json:"title"`
	UUID  string `json:"uuid"`
}

type XJBItem struct {
	Row XJBRow `json:"row"`
}

type XJBResponse struct {
	Data []XJBItem `json:"data"`
}

// getXJBColumn 通用函数获取新京报指定栏目（xjb版本）
func getXJBColumn(columnID int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("page", "1")
	params.Set("column_id", fmt.Sprintf("%d", columnID))
	params.Set("time", "1757213810")
	params.Set("sign", "6abd16d579dddb7eb55d5125034e15f6")

	reqURL, err := url.Parse(xjbBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range xjbHeaders {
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

	var result XJBResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(result.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Data[0]
	newsURL := fmt.Sprintf("https://www.bjnews.com.cn/detail/%s.html", item.Row.UUID)

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Row.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestXJBLatest 获取新京报栏目503最新新闻（xjb版本）
func GetLatestXJBLatest() (*NewsResult, time.Duration) {
	return getXJBColumn(503)
}

// GetLatestXJBSL 获取新京报栏目501最新新闻（xjb版本）
func GetLatestXJBSL() (*NewsResult, time.Duration) {
	return getXJBColumn(501)
}







