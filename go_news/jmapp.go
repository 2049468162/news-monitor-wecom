package main

import (
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	baseURL = "https://yth.ctdsb.net/amc/client/listSpecialContentsByContentClassifyId"
	deviceID = "1fcd566c051246ae889fa56e500f5dcd"
)

// NewsResult 新闻结果结构
type NewsResult struct {
	Title      string
	URL        string
	RequestURL string // 请求的URL（用于错误日志）
	Error      error
}

// ResponseData API响应数据结构
type ResponseData struct {
	Data struct {
		List []struct {
			Title    string `json:"title"`
			ShareURL string `json:"shareUrl"`
			URL      string `json:"url"`
		} `json:"list"`
	} `json:"data"`
}

// genToken 生成Token
func genToken(did string, ts string) string {
	// 第一步：md5("hbrb-app-amc${ts}")
	step1 := fmt.Sprintf("hbrb-app-amc$%s", ts)
	hash1 := md5.Sum([]byte(step1))
	md5_1 := hex.EncodeToString(hash1[:])

	// 第二步：md5("${did}${md5_1}${ts}")
	step2 := fmt.Sprintf("%s$%s$%s", did, md5_1, ts)
	hash2 := md5.Sum([]byte(step2))
	token := hex.EncodeToString(hash2[:])

	return token
}

// GetLatestCTDSB 获取极目新闻最新文章
func GetLatestCTDSB() (*NewsResult, time.Duration) {
	startTime := time.Now()

	// 生成时间戳和Token
	ts := fmt.Sprintf("%d", time.Now().UnixMilli())
	token := genToken(deviceID, ts)

	// 构建请求URL和参数
	reqURL, err := url.Parse(baseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}

	params := url.Values{}
	params.Set("contentClassifyId", "5817")
	params.Set("currentPage", "0")
	params.Set("pageSize", "20")
	reqURL.RawQuery = params.Encode()

	// 创建HTTP请求
	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Dalvik/2.1.0 (Linux; U; Android 13; M2012K11AC Build/TKQ1.221114.001)")
	req.Header.Set("Connection", "Keep-Alive")
	// 注意：不设置Accept-Encoding，让服务器返回未压缩的JSON
	// req.Header.Set("Accept-Encoding", "gzip")  // 已移除，避免gzip压缩问题
	req.Header.Set("requestTime", ts)
	req.Header.Set("deviceId", deviceID)
	req.Header.Set("token", token)

	// 创建HTTP客户端（带超时，超过1.2秒自动结束请求）
	client := &http.Client{
		Timeout: HTTPRequestTimeout, // 1.2秒
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("请求失败: %v", err)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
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

	// 解析JSON
	var responseData ResponseData
	if err := json.Unmarshal(body, &responseData); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	// 检查是否有数据
	if len(responseData.Data.List) == 0 {
		return &NewsResult{Error: fmt.Errorf("未找到文章")}, time.Since(startTime)
	}

	// 获取第一条（最新）
	item := responseData.Data.List[0]
	newsURL := item.ShareURL
	if newsURL == "" {
		newsURL = item.URL
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   newsURL,
		Error: nil,
	}, elapsed
}

// GetLatestCTDSBWithRetry 带重试的获取（可选）
func GetLatestCTDSBWithRetry(maxRetries int) (*NewsResult, time.Duration) {
	var result *NewsResult
	var totalElapsed time.Duration

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			time.Sleep(time.Second * time.Duration(i)) // 递增延迟
		}
		result, elapsed := GetLatestCTDSB()
		totalElapsed += elapsed
		if result.Error == nil {
			return result, totalElapsed
		}
	}

	return result, totalElapsed
}

