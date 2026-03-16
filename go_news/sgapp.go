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

const sgappBaseURL = "https://services.shobserver.cn/news/sectionNews"

var sgappHeaders = map[string]string{
	"User-Agent":      "okhttp/4.10.0",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/x-www-form-urlencoded",
}

type SGAppItem struct {
	ID    json.Number `json:"id"` // 支持number和string两种类型
	Title string `json:"title"`
}

type SGAppResponse struct {
	Object struct {
		OriginalNewsList []SGAppItem `json:"originalNewsList"`
	} `json:"object"`
}

// GetLatestShobserverSection 获取上观新闻指定栏目最新新闻
func GetLatestShobserverSection(sectionID int) (*NewsResult, time.Duration) {
	startTime := time.Now()

	data := url.Values{}
	data.Set("uid", "0")
	data.Set("times", "1765179961090")
	data.Set("sign", "2aa99e7562cd7554b79a835394e5db0f")
	data.Set("pageSize", "10")
	data.Set("sectionId", fmt.Sprintf("%d", sectionID))
	data.Set("pageNum", "1")
	data.Set("versionCode", "11.1.0")
	data.Set("platform", "2")

	req, err := http.NewRequest("POST", sgappBaseURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range sgappHeaders {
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

	var result SGAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Object.OriginalNewsList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是sign/token过期，需要重新抓包更新）")}, time.Since(startTime)
	}

	item := newsList[0]
	newsURL := fmt.Sprintf("https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id=%s", item.ID.String())

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestShobserver 获取上观新闻默认栏目（44）最新新闻
func GetLatestShobserver() (*NewsResult, time.Duration) {
	return GetLatestShobserverSection(44)
}

// GetLatestShobserverSubsection 获取上观新闻指定子栏目最新新闻
func GetLatestShobserverSubsection(subsectionID int, times, sign string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	requestURL := "https://services.shobserver.cn/news/get/subsectionidWithNidPtime"

	data := url.Values{}
	data.Set("uid", "0")
	data.Set("times", times)
	data.Set("lastpublishtime", "0")
	data.Set("pagesize", "10")
	data.Set("sign", sign)
	data.Set("subsectionid", fmt.Sprintf("%d", subsectionID))
	data.Set("page", "1")
	data.Set("lastnewsid", "0")
	data.Set("versionCode", "11.1.0")
	data.Set("platform", "2")

	req, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range sgappHeaders {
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

	var result struct {
		Object struct {
			NewsList []SGAppItem `json:"newsList"`
		} `json:"object"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Object.NewsList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是sign/token过期，需要重新抓包更新）")}, time.Since(startTime)
	}

	item := newsList[0]
	newsURL := fmt.Sprintf("https://www.shobserver.com/staticsg/res/html/web/newsDetail.html?id=%s", item.ID.String())

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestShobserverSubsection7 获取上观新闻子栏目7最新新闻
func GetLatestShobserverSubsection7() (*NewsResult, time.Duration) {
	return GetLatestShobserverSubsection(7, "1765180699456", "5260d9d6460e4faa30847388f4957a7a")
}

// GetLatestShobserverSubsection319 获取上观新闻子栏目319最新新闻
func GetLatestShobserverSubsection319() (*NewsResult, time.Duration) {
	return GetLatestShobserverSubsection(319, "1765181060608", "e5be0fd64079fbd86f1c74cb18ed13e4")
}

