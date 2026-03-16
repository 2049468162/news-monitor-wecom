package main

import (
	"fmt"
	"strings"
	"time"
)

// 统一的超时配置
const (
	// HTTP请求超时时间（超过1.2秒自动结束请求）
	HTTPRequestTimeout = 1200 * time.Millisecond // 1.2秒
)

// formatErrorWithURL 格式化错误信息，包含URL
func formatErrorWithURL(format string, args ...interface{}) string {
	// 如果最后一个参数是URL字符串，则添加到错误信息中
	if len(args) > 0 {
		if url, ok := args[len(args)-1].(string); ok && (strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")) {
			// 移除URL参数，格式化错误信息
			errorMsg := fmt.Sprintf(format, args[:len(args)-1]...)
			return fmt.Sprintf("%s | URL: %s", errorMsg, url)
		}
	}
	return fmt.Sprintf(format, args...)
}



