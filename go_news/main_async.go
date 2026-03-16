package main

import (
	"fmt"
	"sync"
	"time"
)

// 注意：需要同时编译所有相关文件
// go run main_async.go jmapp.go bjd.go bjnews.go ycwb.go hongwang.go pengpai.go sgapp.go dycj.go caixin.go zaobao.go bdapp.go shangyou.go mrjj.go hbrb.go ahapp.go dxxw.go dzplus.go dswbapp.go infzm.go xhs.go jmapp_mirror.go fm.go hbapp.go zlxwapp.go dxapp.go xdplus.go cgapp.go xjb.go utils.go
// 或者直接运行: go run .

// CheckResult 检查结果
type CheckResult struct {
	SourceName string
	Elapsed    time.Duration
	Result     *NewsResult
}

// 注意：NewsSource 和 newsSources 已移到 sources.go 中

// mainTest 测试主函数（用于测试，不用于监控推送）
// 要运行测试，请使用: go run main_async.go sources.go utils.go *.go
func mainTest() {
	fmt.Println("=" + repeat("=", 59))
	fmt.Println("Go异步并发新闻监控系统")
	fmt.Println("=" + repeat("=", 59))
	fmt.Printf("监控 %d 个新闻源:\n", len(newsSources))
	for _, source := range newsSources {
		fmt.Printf("  - %s\n", source.Name)
	}
	fmt.Println("=" + repeat("=", 59))
	fmt.Println()

	// 单次请求测试（测试第一个新闻源）
	fmt.Println("【单次请求测试】")
	fmt.Println("-" + repeat("-", 59))
	if len(newsSources) > 0 {
		result, elapsed := newsSources[0].Func()
		if result.Error != nil {
			fmt.Printf("❌ 获取失败: %v\n", result.Error)
			fmt.Printf("   耗时: %v\n", elapsed)
		} else {
			fmt.Printf("✅ 获取成功\n")
			fmt.Printf("   标题: %s\n", truncate(result.Title, 60))
			fmt.Printf("   链接: %s\n", result.URL)
			fmt.Printf("   耗时: %v\n", elapsed)
		}
	}
	fmt.Println()

	// 并发请求测试
	fmt.Println("【并发请求测试】")
	fmt.Println("-" + repeat("-", 59))
	concurrentStart := time.Now()

	// 使用WaitGroup等待所有goroutine完成
	var wg sync.WaitGroup
	resultsChan := make(chan CheckResult, len(newsSources))

	// 启动goroutine并发请求
	for _, source := range newsSources {
		wg.Add(1)
		go func(src NewsSource) {
			defer wg.Done()
			result, elapsed := src.Func()
			resultsChan <- CheckResult{
				SourceName: src.Name,
				Elapsed:    elapsed,
				Result:     result,
			}
		}(source)
	}

	// 等待所有goroutine完成
	wg.Wait()
	close(resultsChan)

	// 收集结果
	var results []CheckResult
	for result := range resultsChan {
		results = append(results, result)
	}

	concurrentTotalTime := time.Since(concurrentStart)

	// 打印结果
	successCount := 0
	for _, res := range results {
		if res.Result != nil && res.Result.Error == nil {
			fmt.Printf("✅ [%s] 成功\n", res.SourceName)
			fmt.Printf("   标题: %s\n", truncate(res.Result.Title, 60))
			fmt.Printf("   链接: %s\n", res.Result.URL)
			fmt.Printf("   耗时: %v\n", res.Elapsed)
			successCount++
		} else {
			fmt.Printf("❌ [%s] 失败\n", res.SourceName)
			fmt.Printf("   耗时: %v\n", res.Elapsed)
			if res.Result != nil && res.Result.Error != nil {
				fmt.Printf("   原因: %v\n", res.Result.Error)
			} else {
				fmt.Printf("   原因: 返回数据为空\n")
			}
		}
		fmt.Println()
	}

	fmt.Println("-" + repeat("-", 59))
	fmt.Printf("并发总计: %d/%d 成功\n", successCount, len(newsSources))
	fmt.Printf("并发总耗时: %v\n", concurrentTotalTime)

	// 计算平均耗时和性能提升
	var totalElapsed time.Duration
	for _, res := range results {
		totalElapsed += res.Elapsed
	}
	if len(results) > 0 {
		avgElapsed := totalElapsed / time.Duration(len(results))
		fmt.Printf("平均单次耗时: %v\n", avgElapsed)
		if concurrentTotalTime > 0 {
			performanceGain := float64(totalElapsed) / float64(concurrentTotalTime)
			fmt.Printf("性能提升: %.2fx (相比串行)\n", performanceGain)
		}
	}
	fmt.Println()

	fmt.Println("=" + repeat("=", 59))
	fmt.Println("测试完成")
	fmt.Println("=" + repeat("=", 59))
}

