package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// 配置参数
const (
	// 极目新闻API配置
	baseURL  = "https://yth.ctdsb.net/amc/client/listSpecialContentsByContentClassifyId"
	deviceID = "1fcd566c051246ae889fa56e500f5dcd"
	
	// 企业微信Webhook配置
	qyWeChatWebhook = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY"
	
	// 检查间隔（秒）
	checkIntervalSeconds = 0.1
)

// NewsResult 新闻结果结构
type NewsResult struct {
	Title string
	URL   string
	Error error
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

// WeChatMessage 企业微信消息结构
type WeChatMessage struct {
	MsgType  string `json:"msgtype"`
	Markdown struct {
		Content string `json:"content"`
	} `json:"markdown"`
}

// WeChatResponse 企业微信响应结构
type WeChatResponse struct {
	Errcode int    `json:"errcode"`
	Errmsg  string `json:"errmsg"`
}

// StateManager 状态管理器（去重）
type StateManager struct {
	hashes map[string]bool
	lock   sync.RWMutex
}

// NewStateManager 创建状态管理器
func NewStateManager() *StateManager {
	return &StateManager{
		hashes: make(map[string]bool),
	}
}

// AddHash 添加哈希（记录已推送）
func (sm *StateManager) AddHash(hash string) {
	sm.lock.Lock()
	defer sm.lock.Unlock()
	sm.hashes[hash] = true
}

// HasHash 检查哈希是否存在（是否已推送）
func (sm *StateManager) HasHash(hash string) bool {
	sm.lock.RLock()
	defer sm.lock.RUnlock()
	return sm.hashes[hash]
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

// getContentHash 生成内容哈希（用于去重）
func getContentHash(title, url string) string {
	uniqueStr := fmt.Sprintf("%s|%s", title, url)
	hash := md5.Sum([]byte(uniqueStr))
	return hex.EncodeToString(hash[:])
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
	req.Header.Set("requestTime", ts)
	req.Header.Set("deviceId", deviceID)
	req.Header.Set("token", token)

	// 创建HTTP客户端（带超时）
	client := &http.Client{
		Timeout: 10 * time.Second,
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

// PushToWeChat 推送到企业微信
func PushToWeChat(title, url, source string, sendTime time.Time) (bool, time.Duration) {
	startTime := time.Now()

	// 格式化时间戳（精确到毫秒）
	timeStr := sendTime.Format("2006-01-02 15:04:05.000")

	// 构建Markdown内容（包含时间戳）
	content := fmt.Sprintf("%s:%s\n%s\n\n**发送时间**: %s", source, title, url, timeStr)

	// 构建消息体
	msg := WeChatMessage{
		MsgType: "markdown",
	}
	msg.Markdown.Content = content

	// 序列化为JSON
	jsonData, err := json.Marshal(msg)
	if err != nil {
		return false, time.Since(startTime)
	}

	// 发送POST请求
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Post(qyWeChatWebhook, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, time.Since(startTime)
	}
	defer resp.Body.Close()

	// 解析响应
	var result WeChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, time.Since(startTime)
	}

	elapsed := time.Since(startTime)
	return result.Errcode == 0, elapsed
}

// checkAndPush 检查并推送
func checkAndPush(stateManager *StateManager) {
	// 获取最新文章
	fetchStart := time.Now()
	result, fetchElapsed := GetLatestCTDSB()

	if result.Error != nil {
		fmt.Printf("[%s] ❌ 获取失败: %v (耗时: %v)\n",
			time.Now().Format("2006-01-02 15:04:05"), result.Error, fetchElapsed)
		return
	}

	// 生成哈希
	contentHash := getContentHash(result.Title, result.URL)

	// 检查是否已推送
	if stateManager.HasHash(contentHash) {
		fmt.Printf("[%s] ⏭️  无新文章（已推送过）\n",
			time.Now().Format("2006-01-02 15:04:05"))
		fmt.Printf("   标题: %s\n", truncate(result.Title, 50))
		fmt.Printf("   获取耗时: %v\n", fetchElapsed)
		return
	}

	// 记录哈希（防止重复推送）
	stateManager.AddHash(contentHash)

	// 推送到企业微信（记录推送时间）
	pushTime := time.Now()
	success, pushElapsed := PushToWeChat(result.Title, result.URL, "极目新闻", pushTime)

	if success {
		totalElapsed := time.Since(fetchStart)
		fmt.Printf("[%s] ✅ 推送成功\n",
			time.Now().Format("2006-01-02 15:04:05"))
		fmt.Printf("   标题: %s\n", result.Title)
		fmt.Printf("   链接: %s\n", result.URL)
		fmt.Printf("   获取耗时: %v\n", fetchElapsed)
		fmt.Printf("   推送耗时: %v\n", pushElapsed)
		fmt.Printf("   总耗时: %v\n", totalElapsed)
	} else {
		totalElapsed := time.Since(fetchStart)
		fmt.Printf("[%s] ❌ 推送失败（但已记录，不会重复推送）\n",
			time.Now().Format("2006-01-02 15:04:05"))
		fmt.Printf("   标题: %s\n", result.Title)
		fmt.Printf("   链接: %s\n", result.URL)
		fmt.Printf("   获取耗时: %v\n", fetchElapsed)
		fmt.Printf("   推送耗时: %v\n", pushElapsed)
		fmt.Printf("   总耗时: %v\n", totalElapsed)
	}
}

// truncate 截断字符串
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func main() {
	fmt.Println("==========================================")
	fmt.Println("极目新闻速度测试系统")
	fmt.Println("==========================================")
	fmt.Printf("测试时长: 30秒\n")
	fmt.Printf("企业微信Webhook: %s\n", qyWeChatWebhook)
	fmt.Println("==========================================")
	fmt.Println()

	// 测试统计
	var (
		totalCycles     int64  // 总循环次数（完整流程：获取+推送）
		successCycles   int64  // 成功循环次数（获取成功且推送成功）
		failedCycles    int64  // 失败循环次数
		totalFetchTime  time.Duration
		totalPushTime   time.Duration
		totalCycleTime  time.Duration // 总循环时间（获取+推送）
		lock            sync.Mutex
	)

	// 创建状态管理器
	stateManager := NewStateManager()

	// 设置30秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 开始时间
	startTime := time.Now()

	fmt.Println("开始30秒速度测试...")
	fmt.Println("完整流程：获取数据 → 推送到微信")
	fmt.Println()

	// 使用goroutine并发执行完整流程
	done := make(chan bool)
	
	go func() {
		for {
			select {
			case <-ctx.Done():
				done <- true
				return
			default:
				// 完整流程开始时间
				cycleStart := time.Now()

				// 步骤1：获取最新文章
				result, fetchElapsed := GetLatestCTDSB()

				lock.Lock()
				totalCycles++
				totalFetchTime += fetchElapsed
				lock.Unlock()

				if result.Error != nil {
					lock.Lock()
					failedCycles++
					cycleElapsed := time.Since(cycleStart)
					totalCycleTime += cycleElapsed
					lock.Unlock()
					fmt.Printf("[%s] ❌ 循环#%d 失败: 获取数据失败 - %v (获取耗时: %v, 总耗时: %v)\n",
						time.Now().Format("15:04:05"), totalCycles, result.Error, fetchElapsed, cycleElapsed)
					continue
				}

				// 步骤2：推送到企业微信（记录推送时间）
				pushTime := time.Now()
				success, pushElapsed := PushToWeChat(result.Title, result.URL, "极目新闻", pushTime)

				// 计算完整流程耗时
				cycleElapsed := time.Since(cycleStart)

				lock.Lock()
				totalPushTime += pushElapsed
				totalCycleTime += cycleElapsed
				if success {
					successCycles++
					fmt.Printf("[%s] ✅ 循环#%d 成功 (获取: %v, 推送: %v, 总计: %v)\n",
						time.Now().Format("15:04:05"), totalCycles, fetchElapsed, pushElapsed, cycleElapsed)
				} else {
					failedCycles++
					fmt.Printf("[%s] ⚠️  循环#%d 失败: 推送失败 (获取: %v, 推送: %v, 总计: %v)\n",
						time.Now().Format("15:04:05"), totalCycles, fetchElapsed, pushElapsed, cycleElapsed)
				}
				lock.Unlock()

				// 记录哈希（防止重复推送）
				contentHash := getContentHash(result.Title, result.URL)
				stateManager.AddHash(contentHash)
			}
		}
	}()

	// 等待30秒结束
	<-done

	// 计算总耗时
	totalElapsed := time.Since(startTime)

	// 输出统计信息
	fmt.Println()
	fmt.Println("==========================================")
	fmt.Println("测试完成 - 统计信息")
	fmt.Println("==========================================")
	fmt.Printf("测试总时长: %v\n", totalElapsed)
	fmt.Printf("总循环次数: %d (完整流程：获取+推送)\n", totalCycles)
	fmt.Printf("成功循环: %d\n", successCycles)
	fmt.Printf("失败循环: %d\n", failedCycles)
	
	if totalCycles > 0 {
		successRate := float64(successCycles) / float64(totalCycles) * 100
		fmt.Printf("成功率: %.2f%%\n", successRate)
		fmt.Printf("平均循环速度: %.2f 次/秒\n", float64(totalCycles)/totalElapsed.Seconds())
		
		avgFetchTime := totalFetchTime / time.Duration(totalCycles)
		avgPushTime := totalPushTime / time.Duration(totalCycles)
		avgCycleTime := totalCycleTime / time.Duration(totalCycles)
		fmt.Printf("平均获取耗时: %v\n", avgFetchTime)
		fmt.Printf("平均推送耗时: %v\n", avgPushTime)
		fmt.Printf("平均完整流程耗时: %v\n", avgCycleTime)
	}
	fmt.Println("==========================================")
}

