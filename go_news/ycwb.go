package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const ycwbURL = "https://6api.ycwb.com/app_if/getArticlesNew?columnId=110006&lastFileId=0&page=0&adv=1&typeScreen=0&subColId=110006&posionColumnID=0&appVersion=android9.5.1&curVersions=2&appID=1&siteId=2&longitude=0.0&latitude=0.0&device=f4ac0cc372ab13a6&deviceInfo=android12&timestamp=1756886757031&random=32643&signature=744d4eaa1c4924e4ffab0ab82346c721023a55f2e3d0a7d69d7220fbccb32f61"

var ycwbHeaders = map[string]string{
	"User-Agent":      "Dart/3.2 (dart:io)",
	"Accept-Encoding": "gzip",
	"fid":             "751c9a59827c7e3baa51bf6b5767cd35ba05b4cf3068a7ad25a7d7d32d942a30",
}

type YCWBItem struct {
	Title   string      `json:"title"`
	URL     string      `json:"url"`
	ShareURL string     `json:"shareUrl"`
	ColID   interface{} `json:"colID"` // 可能是数字或字符串
	ColId   interface{} `json:"colId"`
	ColumnId interface{} `json:"columnId"`
	ColumnID interface{} `json:"column_id"`
}

type YCWBResponse struct {
	Data struct {
		List []YCWBItem `json:"list"`
	} `json:"data"`
}

// GetLatestYCWB 获取羊城晚报最新文章
func GetLatestYCWB() (*NewsResult, time.Duration) {
	startTime := time.Now()

	req, err := http.NewRequest("GET", ycwbURL, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range ycwbHeaders {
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

	var data YCWBResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := data.Data.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	// 查找colID=203468的文章
	targetColID := 203468
	for _, item := range newsList {
		// 尝试多种可能的字段名和类型
		colID := getColID(item)
		if colID == targetColID {
			url := item.URL
			if url == "" {
				url = item.ShareURL
			}
			if item.Title != "" && url != "" {
				elapsed := time.Since(startTime)
				return &NewsResult{
					Title: item.Title,
					URL:   url,
					Error: nil,
				}, elapsed
			}
		}
	}

	// 如果没找到colID=203468，返回第一条有效文章
	for _, item := range newsList {
		url := item.URL
		if url == "" {
			url = item.ShareURL
		}
		if item.Title != "" && url != "" {
			elapsed := time.Since(startTime)
			return &NewsResult{
				Title: item.Title,
				URL:   url,
				Error: nil,
			}, elapsed
		}
	}

	return &NewsResult{Error: fmt.Errorf("未找到有效文章")}, time.Since(startTime)
}

// getColID 获取colID值（支持多种字段名和类型）
func getColID(item YCWBItem) int {
	// 尝试不同的字段名
	var colID interface{}
	if item.ColID != nil {
		colID = item.ColID
	} else if item.ColId != nil {
		colID = item.ColId
	} else if item.ColumnId != nil {
		colID = item.ColumnId
	} else if item.ColumnID != nil {
		colID = item.ColumnID
	} else {
		return 0
	}

	// 转换为int
	switch v := colID.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case string:
		var result int
		if _, err := fmt.Sscanf(v, "%d", &result); err == nil {
			return result
		}
		return 0
	default:
		return 0
	}
}

