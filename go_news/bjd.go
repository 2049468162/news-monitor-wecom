package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const bjdURL = "https://xinwen.bjd.com.cn/columns/5b16573ae4b02a9fe2d558fb/pages/0/mini/stories.json"

var bjdHeaders = map[string]string{
	"User-Agent":     "bei jing ri bao JSB",
	"Accept-Encoding": "gzip",
	"log-header":     "I am the log request header.",
	"anonymtoken":    "eyJ1dWlkIjoiNjhiN2M1MThlNGIwM2U1OTBkNTBjOThmIiwibmlja25hbWUiOiJtZmtmZnciLCJpbWVpIjoiN2MyOTQzNjdlM2FhMDQxNiIsImNyZWF0ZWQiOjE3NTY4NzQwMDgwODh9",
	"app_key":        "newsroom-cms",
	"app_secret":     "fiipqFJ6SAcrlIs5yypz",
	"client-type":    "app",
}

type BJDStory struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Updated string `json:"updated"` // 可能是数字字符串或ISO日期时间字符串
}

type BJDResponse struct {
	Data struct {
		StoryList []BJDStory `json:"storyList"`
	} `json:"data"`
}

// GetLatestBJDRuiping 获取北京日报"锐评"栏目最新文章
func GetLatestBJDRuiping() (*NewsResult, time.Duration) {
	startTime := time.Now()

	req, err := http.NewRequest("GET", bjdURL, nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range bjdHeaders {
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

	var data BJDResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	// 限制处理数量
	limit := 5
	if len(data.Data.StoryList) < limit {
		limit = len(data.Data.StoryList)
	}

	// 过滤"锐评"并按updated倒序
	var ruiping []BJDStory
	for _, story := range data.Data.StoryList[:limit] {
		// 检查标题是否包含"锐评"
		if containsRuiping(story.Title) {
			ruiping = append(ruiping, story)
		}
	}

	if len(ruiping) == 0 {
		return &NewsResult{Error: fmt.Errorf("未找到含锐评的文章")}, time.Since(startTime)
	}

	// 按updated倒序排序
	sort.Slice(ruiping, func(i, j int) bool {
		// 尝试解析为时间戳或时间字符串
		timeI := parseUpdatedTime(ruiping[i].Updated)
		timeJ := parseUpdatedTime(ruiping[j].Updated)
		return timeI > timeJ
	})

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: ruiping[0].Title,
		URL:   ruiping[0].URL,
		Error: nil,
	}, elapsed
}

// containsRuiping 检查标题是否包含"锐评"
func containsRuiping(title string) bool {
	titleRunes := []rune(title)
	for i := 0; i <= len(titleRunes)-2; i++ {
		if i+1 < len(titleRunes) && titleRunes[i] == '锐' && titleRunes[i+1] == '评' {
			return true
		}
	}
	return false
}

// parseUpdatedTime 解析updated字段为时间戳（毫秒）
func parseUpdatedTime(updated string) int64 {
	// 尝试解析为数字字符串（时间戳）
	if timestamp, err := strconv.ParseInt(updated, 10, 64); err == nil {
		return timestamp
	}
	
	// 尝试解析为ISO 8601日期时间字符串
	// 格式: "2025-10-23T11:01:16.431+0000"
	formats := []string{
		"2006-01-02T15:04:05.000+0000",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z07:00",
		time.RFC3339,
		time.RFC3339Nano,
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, updated); err == nil {
			return t.UnixMilli()
		}
	}
	
	// 如果都解析失败，返回0（会排到最后）
	return 0
}

