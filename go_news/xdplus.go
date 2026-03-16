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

const xdplusBaseURL = "https://appif.xdplus.cn/app_if/getArticlesNew"

var xdplusHeaders = map[string]string{
	"User-Agent":      "Dart/3.2 (dart:io)",
	"Accept-Encoding": "gzip",
	"fid":             "9998dc19b0d12d6811b2c2682ea6117850cb91ac38f1998453fd67b72e62c487",
	"token":           "f11d9e82b4074d61a064d36b4707878e",
}

type XDPlusItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"shareUrl"`
}

type XDPlusResponse struct {
	Data struct {
		List []XDPlusItem `json:"list"`
	} `json:"data"`
}

// GetLatestXDPlus 获取萧山+columnId=28最新新闻
func GetLatestXDPlus() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("columnId", "28")
	params.Set("lastFileId", "0")
	params.Set("page", "0")
	params.Set("adv", "1")
	params.Set("typeScreen", "0")
	params.Set("subColId", "28")
	params.Set("posionColumnID", "0")
	params.Set("appVersion", "android3.3.7")
	params.Set("curVersions", "2")
	params.Set("appID", "1")
	params.Set("siteId", "1")
	params.Set("longitude", "0.0")
	params.Set("latitude", "0.0")
	params.Set("location", "")
	params.Set("device", "5ea19222f3ce1329")
	params.Set("deviceInfo", "android13")
	params.Set("timestamp", "1765351513525")
	params.Set("random", "687145")
	params.Set("signature", "282fceaf1ab2b74845da619defea11e579ecd6f2bfb478c50be8155fddf63a03")

	reqURL, err := url.Parse(xdplusBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range xdplusHeaders {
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

	var result XDPlusResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是token/sign过期，需要重新抓包更新）")}, time.Since(startTime)
	}

	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.ShareURL,
		Error: nil,
	}, elapsed
}







