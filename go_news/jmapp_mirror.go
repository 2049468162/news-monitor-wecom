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

const jmappMirrorBaseURL = "https://papi.jiemian.com/app/category/index"

var jmappMirrorHeaders = map[string]string{
	"User-Agent":      "JiemianNews/10.2.6.3 (android; android 13; brand-Redmi-M2012K11AC)",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"jmNetwork":       "WIFI",
	"jmOSVersion":     "13",
	"jmResolution":    "1080*2276",
	"jmSystemName":    "android",
	"jmVersion":       "10.2.6.3",
	"uid":             "",
	"sid":             "",
	"pptid":           "",
	"code":            "",
	"sct":             "",
	"appChannel":      "channeloppo",
	"jmUDID":           "daf7187f5dea9b3a",
}

type JiemianArticle struct {
	Title string `json:"title"`
	MURL  string `json:"m_url"`
}

type JiemianItem struct {
	Article JiemianArticle `json:"article"`
}

type JiemianResponse struct {
	Code   string `json:"code"`
	Result struct {
		List []JiemianItem `json:"list"`
	} `json:"result"`
}

// GetLatestJiemianMirror 获取界面新闻「镜面」栏目最新文章
func GetLatestJiemianMirror() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("id", "72")
	params.Set("page", "1")
	params.Set("code_p", "52")
	params.Set("code_c", "5201")
	params.Set("ngis_emit_pmats", "1765352192")
	params.Set("ngis", "6a6d9c94c60c08c1da6f49f08dab28d6")

	reqURL, err := url.Parse(jmappMirrorBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", reqURL.String(), nil)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range jmappMirrorHeaders {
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

	var result JiemianResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	if result.Code != "0" {
		return &NewsResult{Error: fmt.Errorf("API返回非成功状态: %s", result.Code)}, time.Since(startTime)
	}

	newsList := result.Result.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空")}, time.Since(startTime)
	}

	item := newsList[0].Article
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.MURL,
		Error: nil,
	}, elapsed
}







