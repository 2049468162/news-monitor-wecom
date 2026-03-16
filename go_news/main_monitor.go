package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// 注意：以下类型和变量定义在其他文件中，不要重复定义
// NewsResult 定义在 jmapp.go
// NewsSource 和 newsSources 定义在 main_async.go  
// truncate 定义在 utils.go

// 配置参数
const (
	// 企业微信Webhook配置（从 soft.py 获取）
	qyWeChatWebhook = "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY"
	
	// 检查间隔（秒，0表示不等待）
	checkIntervalSeconds = 0
	
	// 请求超时（秒）- 超过1.2秒自动结束请求
	requestTimeout = 1.2
	// 注意：HTTPRequestTimeout 定义在 config.go 中，用于所有新闻源请求
)

// WeChatMessage 企业微信消息结构
type WeChatMessage struct {
	MsgType string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

// WeChatResponse 企业微信响应结构
type WeChatResponse struct {
	Errcode int    `json:"errcode"`
	Errmsg  string `json:"errmsg"`
}

// SourceState 单个新闻源的状态
type SourceState struct {
	Hashes    []string  // 哈希列表（最多5条，最新在前）
	Timestamp int64     // 最后更新时间戳
}

// NewsStateManager 新闻状态管理器（类似 soft.py 的 NewsStateManager）
type NewsStateManager struct {
	state map[string]*SourceState // 每个新闻源的状态
	lock  sync.RWMutex
}

// NewNewsStateManager 创建状态管理器
func NewNewsStateManager() *NewsStateManager {
	return &NewsStateManager{
		state: make(map[string]*SourceState),
	}
}

// IsDuplicate 判断是否为重复文章（类似 soft.py 的 is_duplicate）
func (nsm *NewsStateManager) IsDuplicate(sourceName, contentHash string) bool {
	nsm.lock.RLock()
	defer nsm.lock.RUnlock()
	
	entry := nsm.state[sourceName]
	if entry == nil {
		return false
	}
	
	// 检查哈希是否在列表中
	for _, hash := range entry.Hashes {
		if hash == contentHash {
			return true
		}
	}
	return false
}

// UpdateState 更新状态（类似 soft.py 的 update_state）
func (nsm *NewsStateManager) UpdateState(sourceName, contentHash string) {
	nsm.lock.Lock()
	defer nsm.lock.Unlock()
	
	entry := nsm.state[sourceName]
	if entry == nil {
		entry = &SourceState{
			Hashes:    make([]string, 0),
			Timestamp: time.Now().Unix(),
		}
		nsm.state[sourceName] = entry
	}
	
	// 检查是否已存在
	for _, hash := range entry.Hashes {
		if hash == contentHash {
			return // 已存在，不重复添加
		}
	}
	
	// 添加到列表开头（最新在前）
	entry.Hashes = append([]string{contentHash}, entry.Hashes...)
	
	// 保持最多5条
	if len(entry.Hashes) > 5 {
		entry.Hashes = entry.Hashes[:5]
	}
	
	entry.Timestamp = time.Now().Unix()
}

// getContentHash 生成内容哈希（类似 soft.py 的 get_content_hash）
func getContentHash(title, url string) string {
	uniqueStr := fmt.Sprintf("%s|%s", title, url)
	hash := md5.Sum([]byte(uniqueStr))
	return hex.EncodeToString(hash[:])
}

// extractURLFromError 从错误信息中提取URL
func extractURLFromError(errorMsg string) string {
	// 查找 "URL: " 后面的内容
	urlPrefix := "URL: "
	idx := strings.Index(errorMsg, urlPrefix)
	if idx != -1 {
		urlStart := idx + len(urlPrefix)
		// 提取URL（到下一个空格或行尾）
		urlPart := errorMsg[urlStart:]
		// 移除可能的后续内容（如 " |" 或换行）
		if spaceIdx := strings.Index(urlPart, " |"); spaceIdx != -1 {
			return urlPart[:spaceIdx]
		}
		if spaceIdx := strings.Index(urlPart, "\n"); spaceIdx != -1 {
			return urlPart[:spaceIdx]
		}
		return strings.TrimSpace(urlPart)
	}
	return ""
}

// getSourceFileName 根据新闻源名称获取对应的Go文件名
func getSourceFileName(sourceName string) string {
	// 创建新闻源名称到文件名的映射
	fileMap := map[string]string{
		// 财新新闻
		"财新-观点": "caixin.go",
		"财新-专栏": "caixin.go",
		"财新-金融": "caixin.go",
		"财新-民生": "caixin.go",
		"财新-数据": "caixin.go",
		"财新-健康": "caixin.go",
		"财新-宏观": "caixin.go",
		"财新-科技": "caixin.go",
		"财新-商业": "caixin.go",
		// 封面新闻
		"封面新闻": "fm.go",
		// 湖北日报
		"湖北日报-东湖快语": "hbrb.go",
		// 川观新闻
		"川观新闻": "cgapp.go",
		// 河北新闻
		"河北新闻-海报时评": "hbapp.go",
		// 上观新闻
		"上观新闻": "sgapp.go",
		"上观新闻-子栏目7": "sgapp.go",
		"上观新闻-子栏目319": "sgapp.go",
		// 萧山+
		"萧山+": "xdplus.go",
		// 新华社青年
		"新华社青年-1": "xhs.go",
		"新华社青年-2": "xhs.go",
		"新华社青年-3": "xhs.go",
		"新华社青年-4": "xhs.go",
		"新华社青年-5": "xhs.go",
		// 北京日报
		"北京日报-锐评": "bjd.go",
		// 羊城晚报
		"羊城晚报": "ycwb.go",
		// 澎湃新闻
		"澎湃新闻-时论": "pengpai.go",
		"澎湃新闻-中国政库": "pengpai.go",
		"澎湃新闻-澎湃评论": "pengpai.go",
		"澎湃新闻-政知": "pengpai.go",
		"澎湃新闻-经济观察": "pengpai.go",
		// 新京报
		"新京报-快评": "bjnews.go",
		"新京报-社论": "bjnews.go",
		"新京报-专栏": "bjnews.go",
		"新京报-北京新闻": "bjnews.go",
		"新京报-社论2": "bjnews.go",
		// 极目新闻
		"极目新闻": "jmapp.go",
		// 红网新闻
		"红网新闻": "hongwang.go",
		// 第一财经
		"第一财经-壹快评": "dycj.go",
		"第一财经-时评": "dycj.go",
		// 联合早报
		"联合早报-NSDD": "zaobao.go",
		"联合早报-JS": "zaobao.go",
		// 半岛新闻
		"半岛新闻-记者1": "bdapp.go",
		"半岛新闻-记者2": "bdapp.go",
		"半岛新闻-时评": "bdapp.go",
		// 重庆晨报
		"重庆晨报-栏目7749": "shangyou.go",
		"重庆晨报-栏目7752": "shangyou.go",
		// 每日经济新闻
		"每日经济新闻-每经热评": "mrjj.go",
		// 安徽新闻
		"安徽新闻-4307": "ahapp.go",
		"安徽新闻-4307-2": "ahapp.go",
		// 大皖新闻
		"大皖新闻-时评": "dxxw.go",
		"大皖新闻-专题": "dxxw.go",
		// 大河报
		"大河报-468": "dzplus.go",
		"大河报-470": "dzplus.go",
		// 南方都市报
		"南方都市报": "dswbapp.go",
		// 南方周末
		"南方周末-方舟评论": "infzm.go",
		"南方周末-其他1": "infzm.go",
		"南方周末-其他2": "infzm.go",
		"南方周末-其他3": "infzm.go",
		"南方周末-其他4": "infzm.go",
		// 界面新闻
		"界面新闻-镜面": "jmapp_mirror.go",
		// 中青在线
		"中青在线-纵览快评": "zlxwapp.go",
		// 大湘新闻
		"大湘新闻": "dxapp.go",
	}
	
	if fileName, ok := fileMap[sourceName]; ok {
		return fileName
	}
	// 如果找不到映射，返回默认值
	return "unknown.go"
}

// PushToWeChat 推送到企业微信（类似 soft.py 的 push_wechat）
func PushToWeChat(title, url, source string) bool {
	// 构建普通文本内容（URL 作为普通文本显示，不使用超链接格式）
	content := fmt.Sprintf("%s\n\n标题: %s\n\n链接: %s", 
		source, title, url)
	
	// 构建消息体
	msg := WeChatMessage{
		MsgType: "text",
	}
	msg.Text.Content = content
	
	// 序列化为JSON
	jsonData, err := json.Marshal(msg)
	if err != nil {
		fmt.Printf("推送失败: 序列化JSON失败: %v\n", err)
		return false
	}
	
	// 发送POST请求（超时1.2秒）
	client := &http.Client{
		Timeout: HTTPRequestTimeout, // 使用统一的超时配置（1.2秒）
	}
	resp, err := client.Post(qyWeChatWebhook, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("推送失败: 请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()
	
	// 解析响应
	var result WeChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("推送失败: 解析响应失败: %v\n", err)
		return false
	}
	
	return result.Errcode == 0
}

// MonitorCheckResult 监控检查结果（包含统计信息）
type MonitorCheckResult struct {
	Message    string
	IsSuccess  bool
	IsFailed   bool
	IsSkipped  bool
}

// checkSource 检查单个新闻源（类似 soft.py 的 check_source）
func checkSource(source NewsSource, stateManager *NewsStateManager) MonitorCheckResult {
	sourceName := source.Name
	
	// 获取最新文章
	result, elapsed := source.Func()
	
	// 检查是否获取成功
	if result == nil || result.Error != nil {
		return MonitorCheckResult{
			Message:  fmt.Sprintf("[%s] 获取文章失败: %v (耗时: %v)", sourceName, result.Error, elapsed),
			IsFailed: true,
		}
	}
	
	// 检查标题和链接是否为空
	if result.Title == "" || result.URL == "" {
		return MonitorCheckResult{
			Message:  fmt.Sprintf("[%s] 标题或链接为空，已跳过 (耗时: %v)", sourceName, elapsed),
			IsSkipped: true,
		}
	}
	
	// 生成哈希
	currentHash := getContentHash(result.Title, result.URL)
	
	// 检查是否重复
	if stateManager.IsDuplicate(sourceName, currentHash) {
		return MonitorCheckResult{
			Message:  fmt.Sprintf("[%s] 无新文章（已推送过） (耗时: %v)", sourceName, elapsed),
			IsSkipped: true,
		}
	}
	
	// 先记录哈希（防止重复），再尝试推送
	stateManager.UpdateState(sourceName, currentHash)
	
	// 推送到企业微信
	if PushToWeChat(result.Title, result.URL, sourceName) {
		titlePreview := truncate(result.Title, 20)
		return MonitorCheckResult{
			Message:   fmt.Sprintf("[%s] 推送成功: %s... (耗时: %v)", sourceName, titlePreview, elapsed),
			IsSuccess: true,
		}
	} else {
		return MonitorCheckResult{
			Message:  fmt.Sprintf("[%s] 推送失败，但已记录哈希防止重复推送 (耗时: %v)", sourceName, elapsed),
			IsFailed: true,
		}
	}
}

// mainLoop 主监控循环（类似 soft.py 的 main_loop）
func mainLoop() {
	fmt.Println("新闻监控已启动，监控以下来源：")
	for _, source := range newsSources {
		fmt.Printf("- %s\n", source.Name)
	}
	fmt.Println()
	
	// 创建状态管理器
	stateManager := NewNewsStateManager()
	
	// 统计变量（累计）
	var (
		totalSuccess int64
		totalFailed  int64
		totalSkipped int64
		lock         sync.Mutex
	)
	
	// 主循环
	for {
		startTime := time.Now()
		
		// 使用goroutine并发检查所有新闻源
		var wg sync.WaitGroup
		resultsChan := make(chan MonitorCheckResult, len(newsSources))
		
		// 启动goroutine并发检查
		for _, source := range newsSources {
			wg.Add(1)
			go func(src NewsSource) {
				defer wg.Done()
				result := checkSource(src, stateManager)
				resultsChan <- result
			}(source)
		}
		
		// 等待所有goroutine完成
		wg.Wait()
		close(resultsChan)
		
		// 收集结果并统计
		var results []MonitorCheckResult
		var successCount, failedCount, skippedCount int
		
		for result := range resultsChan {
			results = append(results, result)
			if result.IsSuccess {
				successCount++
			} else if result.IsFailed {
				failedCount++
			} else if result.IsSkipped {
				skippedCount++
			}
		}
		
		// 更新累计统计
		lock.Lock()
		totalSuccess += int64(successCount)
		totalFailed += int64(failedCount)
		totalSkipped += int64(skippedCount)
		lock.Unlock()
		
		// 分类收集结果
		var successResults, failedResults, skippedResults []MonitorCheckResult
		for _, result := range results {
			if result.IsSuccess {
				successResults = append(successResults, result)
			} else if result.IsFailed {
				failedResults = append(failedResults, result)
			} else if result.IsSkipped {
				skippedResults = append(skippedResults, result)
			}
		}
		
		elapsed := time.Since(startTime)
		fmt.Printf("%s 检查结果:\n", time.Now().Format("2006-01-02 15:04:05"))
		
		// 先输出成功和跳过的（正常情况）
		for _, result := range successResults {
			fmt.Println(result.Message)
		}
		for _, result := range skippedResults {
			fmt.Println(result.Message)
		}
		
		// 单独输出失败和404错误（醒目显示）
		if len(failedResults) > 0 {
			fmt.Println("\n========== 错误和404信息 ==========")
			for _, result := range failedResults {
				// 从消息中提取新闻源名称（格式：[新闻源名称] ...）
				sourceName := ""
				if idx := strings.Index(result.Message, "]"); idx != -1 {
					if startIdx := strings.Index(result.Message, "["); startIdx != -1 && startIdx < idx {
						sourceName = result.Message[startIdx+1 : idx]
					}
				}
				
				// 获取对应的Go文件名
				fileName := getSourceFileName(sourceName)
				
				// 提取URL（如果错误信息中包含）
				url := extractURLFromError(result.Message)
				
				// 检查是否是404错误
				if strings.Contains(result.Message, "HTTP错误: 404") {
					fmt.Printf("❌ [404错误] %s\n", result.Message)
					fmt.Printf("   📁 源文件: %s\n", fileName)
					if url != "" {
						fmt.Printf("   🔗 请求URL: %s\n", url)
					}
				} else if strings.Contains(result.Message, "请求失败") || strings.Contains(result.Message, "HTTP错误") {
					fmt.Printf("❌ [请求失败] %s\n", result.Message)
					fmt.Printf("   📁 源文件: %s\n", fileName)
					if url != "" {
						fmt.Printf("   🔗 请求URL: %s\n", url)
					}
				} else {
					fmt.Printf("❌ [报错] %s\n", result.Message)
					fmt.Printf("   📁 源文件: %s\n", fileName)
					if url != "" {
						fmt.Printf("   🔗 请求URL: %s\n", url)
					}
				}
			}
			fmt.Println("===================================\n")
		}
		
		// 输出本次统计
		fmt.Printf("本次统计: 成功 %d | 失败 %d | 跳过 %d | 总计 %d\n", 
			successCount, failedCount, skippedCount, len(newsSources))
		
		// 输出累计统计
		lock.Lock()
		fmt.Printf("累计统计: 成功 %d | 失败 %d | 跳过 %d | 总耗时 %v\n\n", 
			totalSuccess, totalFailed, totalSkipped, elapsed)
		lock.Unlock()
		
		// 计算等待时间
		sleepTime := checkIntervalSeconds - elapsed.Seconds()
		if sleepTime > 0 {
			time.Sleep(time.Duration(sleepTime * float64(time.Second)))
		}
	}
}

// main 主函数
func main() {
	mainLoop()
}

