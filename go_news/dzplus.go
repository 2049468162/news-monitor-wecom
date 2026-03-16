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

const dzplusBaseURL = "https://api.dzplus.dzng.com/gateway/news/api/queryNewsListByColumn"

var dzplusHeaders = map[string]string{
	"User-Agent":      "Dart/3.6 (dart:io)",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/json",
	"source":          "1",
	"device-imei":     "1ca4b7aabf043105",
	"city":            "6LS16Ziz5biC",
	"version":         "10.0.1",
	"getui-token":     "",
	"client-type":     "2",
	"client-imei":     "1ca4b7aabf043105",
	"Cookie":          "HWWAFSESID=3f52c9dbe0cec12dd4; HWWAFSESTIME=1756964468950",
}

type DZPlusPayload struct {
	ColumnID string `json:"columnId"`
	PageNo   int    `json:"pageNo"`
	PageSize int    `json:"pageSize"`
}

type DZPlusItem struct {
	Title  string `json:"title"`
	NewsID string `json:"newsId"`
}

type DZPlusResponse struct {
	Data []DZPlusItem `json:"data"`
}

// getDZPlusColumn 通用函数获取大河报指定栏目
func getDZPlusColumn(columnID string) (*NewsResult, time.Duration) {
	startTime := time.Now()

	payload := DZPlusPayload{
		ColumnID: columnID,
		PageNo:   1,
		PageSize: 20,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", dzplusBaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range dzplusHeaders {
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

	var result DZPlusResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if len(result.Data) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := result.Data[0]
	newsURL := fmt.Sprintf("https://dz.dzng.com/general/0/%s", item.NewsID)

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestDZPlus 获取大河报468栏目最新新闻
func GetLatestDZPlus() (*NewsResult, time.Duration) {
	return getDZPlusColumn("468")
}

// GetLatestDZPlus1 获取大河报470栏目最新新闻
func GetLatestDZPlus1() (*NewsResult, time.Duration) {
	return getDZPlusColumn("470")
}







