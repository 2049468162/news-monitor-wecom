package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const hongwangURL = "https://a.rednet.cn/dispatch"

var hongwangHeaders = map[string]string{
	"User-Agent":      "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/json",
	"traceId":         "2f598da180fa4ad7b6236c70f5ebdd1b",
	"bizOp":           "queryIndividuationListNew",
	"bizType":         "contentIndexDigest",
	"terminal":        "3",
	"version":         "14.5",
	"userid":          "EWYCZpEDqvLvMhdqygXLAA==",
}

type HongwangData struct {
	LevelFlag interface{} `json:"levelFlag"`
	Datetime  interface{} `json:"datetime"`
	PageSize  int         `json:"pageSize"`
	SiteID    int         `json:"siteId"`
	ChannelID int         `json:"channelId"`
}

type HongwangItem struct {
	Title    string `json:"title"`
	ShareURL string `json:"shareUrl"`
	Author   string `json:"author"`
}

type HongwangResponse struct {
	Data struct {
		DigestList []HongwangItem `json:"digestList"`
	} `json:"data"`
}

// GetLatestHongwang 获取红网新闻最新文章
func GetLatestHongwang() (*NewsResult, time.Duration) {
	startTime := time.Now()

	data := HongwangData{
		LevelFlag: nil,
		Datetime:  nil,
		PageSize:  20,
		SiteID:    6,
		ChannelID: 5153,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", hongwangURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range hongwangHeaders {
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
	
	// 检查Content-Encoding，如果是gzip则解压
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

	var result HongwangResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Data.DigestList
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	// 查找有作者的文章
	for _, item := range newsList {
		if item.Author != "" {
			if item.Title != "" && item.ShareURL != "" {
				elapsed := time.Since(startTime)
				return &NewsResult{
					Title: item.Title,
					URL:   item.ShareURL,
					Error: nil,
				}, elapsed
			}
		}
	}

	// 如果没找到有作者的文章，返回第一条有效文章
	for _, item := range newsList {
		if item.Title != "" && item.ShareURL != "" {
			elapsed := time.Since(startTime)
			return &NewsResult{
				Title: item.Title,
				URL:   item.ShareURL,
				Error: nil,
			}, elapsed
		}
	}

	return &NewsResult{Error: fmt.Errorf("未找到有效文章")}, time.Since(startTime)
}








