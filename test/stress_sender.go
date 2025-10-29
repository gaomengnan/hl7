package test

import (
	"fmt"
	"net"
	"time"
)

// 简单的压力测试脚本
// 使用方法: go run stress_test.go
func StressTest() {
	// 统计变量
	var (
		totalSent      int // 总发送数
		totalProcessed int // 总处理数（收到AA响应）
		totalRejected  int // 总拒绝数（收到AR响应）
		totalFailed    int // 总失败数
	)

	// 服务器地址
	serverAddr := "localhost:8086"
	totalMessages := 1000
	sendInterval := 1 * time.Second

	fmt.Println("========================================")
	fmt.Println("速率限制压力测试")
	fmt.Println("========================================")
	fmt.Println("测试配置:")
	fmt.Printf("  - 发送频率: 1条/%v\n", sendInterval)
	fmt.Printf("  - 总发送量: %d条\n", totalMessages)
	fmt.Println("  - 速率限制: 1条/30秒 (配置在 config/settings.yml)")
	fmt.Printf("  - 预期处理: ~%d条\n", (totalMessages/int(sendInterval.Seconds()))*1/30+2)
	fmt.Printf("  - 预期拒绝: ~%d条\n", totalMessages-((totalMessages/int(sendInterval.Seconds()))*1/30+2))
	fmt.Println("========================================")
	fmt.Println()

	startTime := time.Now()

	// 发送消息
	for i := 1; i <= totalMessages; i++ {
		// 构造 HL7 消息
		controlID := fmt.Sprintf("MSG%09d", i)
		hl7Message := buildHL7MessageSimple(controlID)

		// 连接到服务器
		conn, err := net.DialTimeout("tcp", serverAddr, 3*time.Second)
		if err != nil {
			totalFailed++
			if i%100 == 0 {
				fmt.Printf("[%4d] ❌ 连接失败: %v\n", i, err)
			}
			time.Sleep(sendInterval)
			continue
		}

		// 设置读写超时
		conn.SetDeadline(time.Now().Add(5 * time.Second))

		// 发送消息
		_, err = conn.Write([]byte(hl7Message))
		if err != nil {
			totalFailed++
			conn.Close()
			time.Sleep(sendInterval)
			continue
		}
		totalSent++

		// 读取响应
		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)
		conn.Close()

		if err != nil {
			totalFailed++
			time.Sleep(sendInterval)
			continue
		}

		response := string(buffer[:n])

		// 判断响应类型
		if containsStr(response, "MSA|AA") {
			totalProcessed++
			if i <= 10 || i%100 == 0 {
				fmt.Printf("[%4d] ✅ 消息已处理 (AA)\n", i)
			}
		} else if containsStr(response, "AR") {
			totalRejected++
			if i <= 10 || i%100 == 0 {
				fmt.Printf("[%4d] ⚠️  消息被拒绝 (AR) - 达到速率限制\n", i)
			}
		}

		// 每100条显示进度
		if i%100 == 0 {
			fmt.Printf("\n进度: %d/%d | 处理: %d | 拒绝: %d | 失败: %d\n\n",
				i, totalMessages, totalProcessed, totalRejected, totalFailed)
		}

		// 等待指定间隔
		time.Sleep(sendInterval)
	}

	// 计算耗时
	duration := time.Since(startTime)

	// 输出统计结果
	fmt.Println("\n========================================")
	fmt.Println("测试结果统计")
	fmt.Println("========================================")
	fmt.Printf("总耗时: %v\n", duration)
	fmt.Printf("总发送: %d 条\n", totalSent)
	fmt.Printf("已处理: %d 条 (%.2f%%)\n",
		totalProcessed,
		float64(totalProcessed)/float64(totalSent)*100)
	fmt.Printf("已拒绝: %d 条 (%.2f%%)\n",
		totalRejected,
		float64(totalRejected)/float64(totalSent)*100)
	fmt.Printf("失败数: %d 条\n", totalFailed)
	fmt.Println("========================================")
	fmt.Println()
	fmt.Printf("实际处理速率: %.2f 条/分钟\n", float64(totalProcessed)/(duration.Minutes()))
	fmt.Println("预期处理速率: 2.00 条/分钟 (每30秒1条)")
	fmt.Println("========================================")
}

// buildHL7MessageSimple 构造一个简单的 HL7 消息
func buildHL7MessageSimple(controlID string) string {
	timestamp := time.Now().Format("20060102150405")

	// HL7 消息格式
	message := "\x0B" + // 开始字符
		fmt.Sprintf("MSH|^~\\&|HIS|Hospital|HL7Server|Lab|%s||ORU^R01|%s|P|2.5\r", timestamp, controlID) +
		fmt.Sprintf("PID|1||P%s||测试患者^张三||19800101|M\r", controlID) +
		fmt.Sprintf("OBR|1||%s|HR^心率||%s\r", controlID, timestamp) +
		"OBX|1|NM|HR^心率||85|bpm|60-100|N\r" +
		"\x1C\x0D" // 结束字符

	return message
}

// containsStr 检查字符串是否包含子串
func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
