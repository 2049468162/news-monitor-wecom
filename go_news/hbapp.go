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

const hbappBaseURL = "https://appnews.dzwww.com/news.php"

var hbappHeaders = map[string]string{
	"User-Agent":      "okhttp/3.12.13",
	"Connection":      "Keep-Alive",
	"Accept-Encoding": "gzip",
	"Content-Type":    "application/x-www-form-urlencoded",
}

type HBAppNewsContent struct {
	URL string `json:"url"`
}

type HBAppItem struct {
	Title       string           `json:"title"`
	NewsContent HBAppNewsContent `json:"news_content"`
}

type HBAppVariable struct {
	List []HBAppItem `json:"list"`
}

type HBAppResponse struct {
	Variable HBAppVariable `json:"variable"`
}

// GetLatestHBAppSP 获取海报时评最新新闻
func GetLatestHBAppSP() (*NewsResult, time.Duration) {
	startTime := time.Now()

	params := url.Values{}
	params.Set("m", "list")
	params.Set("news_icon", "海报时评")

	formData := url.Values{}
	//{
	//    "p": "mb1oLa4afvNjK7G5u5EAhVCh3RIWJFjXZicPo8wJpUJGeKSqBW6sX2bte/PINb30VSlV/cNjFdc+6dbmOKk2G1V/eYRzgEFLKOmOUq5d776Rd0yhj0MkF0AAhGT5dDegYw8Ybep5ZVv75g3CAgUA7sF1ebpVpflH2D0IVy0jbY9pYrx2//OAFgg1P990QdjP4ffiACQUHf7n2SFiFXMC+F8APpWdrKzfckoUQW9cknLKFRpf/7V9zvLtnt30W8UZZJan2zZDpBtL1fNtMgjMF9M=",
	//    "sign": "h2f4KwD2SmQfJaceu9fu1nC6UZNccUs/eDBLYN3EYy/xH5ejYEc6q3vVoTsyYrBeSoYc8IeFF7HSZTrMGtmj+yopgWJ3rYLm1B8MutRekTHkJBokdyfuq72MF3I2n2PTVr4DRzQi1/T9V9D2HF/6j6lS+xKhstXUNMDZ0JHdc1JGz/NPM//gZ/VgJKcAwGLo8VmDWtVUe3ZoUBchBddgtq4Pn9GEph28y397UNOLtooF/7vql5MiHMISmg2ye/zWKQaCwrSFaEp7Qq/ICasGMfynotDr7J1gcfW4duaAZUwAS57PG2WQo73EgGC0XevpeUpGSc8Z1U5WZmjuxxhcz60aBBSSj2LYrQUCfUfjtUW0bBI6Ckc0WUoZg1HTId0BgpBEfyXCSpxJ8Mmelqi9rEfonGa8vg7MAdce7sOE3Wiwa6heVaAIEbrpxTRnSJX4rV5gEMIlscKu4NTpgRwwuLvpMi2tABjSO9QLqqk2lcgkXeFVjMhHYLDgon9+faFM6MstLjhHw7x3UKHWLechn9rsmPKyERv1gTo=",
	//}

	formData.Set("p", "mb1oLa4afvNjK7G5u5EAhVCh3RIWJFjXZicPo8wJpUJGeKSqBW6sX2bte/PINb30VSlV/cNjFdc+6dbmOKk2G1V/eYRzgEFLKOmOUq5d776Rd0yhj0MkF0AAhGT5dDegYw8Ybep5ZVv75g3CAgUA7sF1ebpVpflH2D0IVy0jbY9pYrx2//OAFgg1P990QdjP4ffiACQUHf7n2SFiFXMC+F8APpWdrKzfckoUQW9cknLKFRpf/7V9zvLtnt30W8UZZJan2zZDpBtL1fNtMgjMF9M=")
	formData.Set("sign", "h2f4KwD2SmQfJaceu9fu1nC6UZNccUs/eDBLYN3EYy/xH5ejYEc6q3vVoTsyYrBeSoYc8IeFF7HSZTrMGtmj+yopgWJ3rYLm1B8MutRekTHkJBokdyfuq72MF3I2n2PTVr4DRzQi1/T9V9D2HF/6j6lS+xKhstXUNMDZ0JHdc1JGz/NPM//gZ/VgJKcAwGLo8VmDWtVUe3ZoUBchBddgtq4Pn9GEph28y397UNOLtooF/7vql5MiHMISmg2ye/zWKQaCwrSFaEp7Qq/ICasGMfynotDr7J1gcfW4duaAZUwAS57PG2WQo73EgGC0XevpeUpGSc8Z1U5WZmjuxxhcz60aBBSSj2LYrQUCfUfjtUW0bBI6Ckc0WUoZg1HTId0BgpBEfyXCSpxJ8Mmelqi9rEfonGa8vg7MAdce7sOE3Wiwa6heVaAIEbrpxTRnSJX4rV5gEMIlscKu4NTpgRwwuLvpMi2tABjSO9QLqqk2lcgkXeFVjMhHYLDgon9+faFM6MstLjhHw7x3UKHWLechn9rsmPKyERv1gTo=")

	reqURL, err := url.Parse(hbappBaseURL)
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("解析URL失败: %v", err)}, time.Since(startTime)
	}
	reqURL.RawQuery = params.Encode()

	req, err := http.NewRequest("POST", reqURL.String(), strings.NewReader(formData.Encode()))
	if err != nil {
		return &NewsResult{Error: fmt.Errorf("创建请求失败: %v", err)}, time.Since(startTime)
	}

	for k, v := range hbappHeaders {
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

	var result HBAppResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return &NewsResult{Error: fmt.Errorf("解析JSON失败: %v", err)}, time.Since(startTime)
	}

	newsList := result.Variable.List
	if len(newsList) == 0 {
		return &NewsResult{Error: fmt.Errorf("列表为空（可能是token/sign过期，需要重新抓包更新）")}, time.Since(startTime)
	}

	item := newsList[0]
	elapsed := time.Since(startTime)
	return &NewsResult{
		Title: item.Title,
		URL:   item.NewsContent.URL,
		Error: nil,
	}, elapsed
}
