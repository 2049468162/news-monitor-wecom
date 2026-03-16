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

const zlxwappSearchURL = "https://zldeployment.hebnews.cn/gateway/news/search"
const zlxwappContentURL = "https://zldeployment.hebnews.cn/gateway/news/commennews_content.do"

var zlxwappHeaders = map[string]string{
	"User-Agent":        "QLYDPro/3.0.8(Android)",
	"Connection":        "Keep-Alive",
	"Accept-Encoding":   "gzip",
	"Content-Type":      "application/json; charset=UTF-8",
	"state":             "xyz",
	"Authorization":     "Basic eXpkcy1hcHA6eXpkcy1hcHA=",
	"token":             "",
	"client_imei":       "5adcffd09b10cea3",
	"version":           "9.1.0",
	"version_zl":        "1.0.0",
	"source":            "1",
	"client_type":       "1",
	"site":              "",
	"getui_token":       "ab86774f13223e5af1a603219bf366e4",
	"Coordinates":       "114.518783,38.034183",
	"city":              "",
	"density":           "2.75",
	"simOperatorName":   "UnKnow",
	"networkType":       "4G",
	"appPackage":        "cn.hebnews.zonglan",
	"appVer":            "3.0.8",
	"osVersion":         "13",
	"androidId":         "5adcffd09b10cea3",
	"deviceId":          "5adcffd09b10cea3",
	"deviceImei":        "",
	"deviceOaid":        "5adcffd09b10cea3",
	"deviceUa":          "Mozilla/5.0 (Linux; Android 13; M2012K11AC Build/TKQ1.221114.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/116.0.0.0 Mobile Safari/537.36",
	"canary":            "",
}

type ZLXWAppSearchPayload struct {
	Keyword  string `json:"keyword"`
	Pageno   int    `json:"pageno"`
	Pagesize int    `json:"pagesize"`
}

type ZLXWAppRecord struct {
	NewsTitle string `json:"newstitle"`
	NewsID    string `json:"newsid"`
}

type ZLXWAppSearchResponse struct {
	Code json.Number `json:"code"` // 支持string和int两种类型
	Data struct {
		Records []ZLXWAppRecord `json:"records"`
	} `json:"data"`
}

type ZLXWAppContentPayload struct {
	Token   string `json:"token"`
	NewsID  string `json:"newsid"`
	CityID  string `json:"cityId"`
}

type ZLXWAppContentResponse struct {
	Data struct {
		ShareURL string `json:"share_url"`
	} `json:"data"`
}

// GetLatestZLXWAppTongju 获取中青在线纵览快评最新文章
func GetLatestZLXWAppTongju() (*NewsResult, time.Duration) {
	startTime := time.Now()

	// 第一步：搜索
	searchPayload := ZLXWAppSearchPayload{
		Keyword:  "纵览快评",
		Pageno:   1,
		Pagesize: 10,
	}

	jsonData, err := json.Marshal(searchPayload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化搜索JSON失败: %v", err)}, time.Since(startTime)
	}

	req, err := http.NewRequest("POST", zlxwappSearchURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建搜索请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range zlxwappHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: HTTPRequestTimeout} // 1.2秒
	resp, err := client.Do(req)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("搜索请求失败: %v", err)}, time.Since(startTime)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("搜索HTTP错误: %d", resp.StatusCode)}, time.Since(startTime)
	}

	// 读取搜索响应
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
		return &NewsResult{Error: fmt.Errorf("读取搜索响应失败: %v", err)}, time.Since(startTime)
	}

	var searchResult ZLXWAppSearchResponse
	if err := json.Unmarshal(body, &searchResult); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析搜索JSON失败: %v", err)}, time.Since(startTime)
	}

	// 将json.Number转换为int进行比较
	codeInt, err := searchResult.Code.Int64()
	if err != nil {
		// 如果转换失败，尝试从字符串解析
		codeStr := searchResult.Code.String()
		if codeStr != "200" && codeStr != "0" {
			return &NewsResult{Error: fmt.Errorf("搜索API返回非成功状态: %s", codeStr)}, time.Since(startTime)
		}
	} else {
		if codeInt != 200 && codeInt != 0 {
			return &NewsResult{Error: fmt.Errorf("搜索API返回非成功状态: %d", codeInt)}, time.Since(startTime)
		}
	}

	records := searchResult.Data.Records
	if len(records) == 0 {
		return &NewsResult{Error: fmt.Errorf("搜索结果为空")}, time.Since(startTime)
	}

	record := records[0]

	// 第二步：获取内容详情
	contentPayload := ZLXWAppContentPayload{
		Token:  "",
		NewsID: record.NewsID,
		CityID: "135",
	}

	contentJsonData, err := json.Marshal(contentPayload)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("序列化内容JSON失败: %v", err)}, time.Since(startTime)
	}

	contentReq, err := http.NewRequest("POST", zlxwappContentURL, bytes.NewBuffer(contentJsonData))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建内容请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range zlxwappHeaders {
		contentReq.Header.Set(k, v)
	}

	contentResp, err := client.Do(contentReq)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("内容请求失败: %v", err)}, time.Since(startTime)
	}
	defer contentResp.Body.Close()

	if contentResp.StatusCode != http.StatusOK {
		return &NewsResult{Error: fmt.Errorf("内容HTTP错误: %d", contentResp.StatusCode)}, time.Since(startTime)
	}

	// 读取内容响应
	var contentReader io.Reader = contentResp.Body
	contentEncoding2 := contentResp.Header.Get("Content-Encoding")
	if strings.Contains(strings.ToLower(contentEncoding2), "gzip") {
		gzipReader, err := gzip.NewReader(contentResp.Body)
		if err != nil {
			return &NewsResult{Error: fmt.Errorf("创建内容gzip解压器失败: %v", err)}, time.Since(startTime)
		}
		defer gzipReader.Close()
		contentReader = gzipReader
	}

	contentBody, err := io.ReadAll(contentReader)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("读取内容响应失败: %v", err)}, time.Since(startTime)
	}

	var contentResult ZLXWAppContentResponse
	if err := json.Unmarshal(contentBody, &contentResult); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析内容JSON失败: %v", err)}, time.Since(startTime)
	}

	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: record.NewsTitle,
		URL:   contentResult.Data.ShareURL,
		Error: nil,
	}, elapsed
}







