package test

import (
	"fmt"
	"net"
	"time"
)

// 快速测试脚本 - 100条消息
// 使用方法: go run test/quick_test.go
func QuickTest() {
	var (
		totalSent      int
		totalProcessed int
		totalRejected  int
		totalFailed    int
	)

	serverAddr := "localhost:8086"
	totalMessages := 100
	sendInterval := 1 * time.Second

	fmt.Println("========================================")
	fmt.Println("速率限制快速测试 (100条消息)")
	fmt.Println("========================================")
	fmt.Printf("发送频率: 1条/%v\n", sendInterval)
	fmt.Printf("总发送量: %d条\n", totalMessages)
	fmt.Println("速率限制: 1条/30秒")
	fmt.Println("预期处理: ~3-4条")
	fmt.Println("预期拒绝: ~96-97条")
	fmt.Println("========================================")
	fmt.Println()

	startTime := time.Now()

	for i := 1; i <= totalMessages; i++ {
		controlID := fmt.Sprintf("TEST%06d", i)
		hl7Message := buildMessage(controlID)

		conn, err := net.DialTimeout("tcp", serverAddr, 3*time.Second)
		if err != nil {
			totalFailed++
			fmt.Printf("[%3d] ❌ 连接失败\n", i)
			time.Sleep(sendInterval)
			continue
		}

		conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, err = conn.Write([]byte(hl7Message))
		if err != nil {
			totalFailed++
			conn.Close()
			time.Sleep(sendInterval)
			continue
		}
		totalSent++

		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)
		conn.Close()

		if err != nil {
			totalFailed++
			time.Sleep(sendInterval)
			continue
		}

		response := string(buffer[:n])

		if contains(response, "MSA|AA") {
			totalProcessed++
			fmt.Printf("[%3d] ✅ 已处理 (AA) - 累计处理: %d\n", i, totalProcessed)
		} else if contains(response, "AR") {
			totalRejected++
			fmt.Printf("[%3d] ⚠️  已拒绝 (AR) - 达到速率限制\n", i)
		}

		if i%10 == 0 {
			fmt.Printf("\n--- 进度: %d/%d | 处理: %d | 拒绝: %d ---\n\n",
				i, totalMessages, totalProcessed, totalRejected)
		}

		time.Sleep(sendInterval)
	}

	duration := time.Since(startTime)

	fmt.Println("\n========================================")
	fmt.Println("测试结果")
	fmt.Println("========================================")
	fmt.Printf("耗时: %v\n", duration)
	fmt.Printf("发送: %d 条\n", totalSent)
	fmt.Printf("处理: %d 条 (%.1f%%)\n", totalProcessed, float64(totalProcessed)/float64(totalSent)*100)
	fmt.Printf("拒绝: %d 条 (%.1f%%)\n", totalRejected, float64(totalRejected)/float64(totalSent)*100)
	fmt.Printf("失败: %d 条\n", totalFailed)
	fmt.Printf("\n实际处理速率: %.2f 条/分钟\n", float64(totalProcessed)/duration.Minutes())
	fmt.Println("预期处理速率: 2.00 条/分钟")
	fmt.Println("========================================")
}

func buildMessage(controlID string) string {
	timestamp := time.Now().Format("20060102150405")
	return "\x0B" +
		fmt.Sprintf("MSH|^~\\&|HIS|Hospital|HL7Server|Lab|%s||ORU^R01|%s|P|2.5\r", timestamp, controlID) +
		fmt.Sprintf("PID|1||P%s||测试^患者||19900101|M\r", controlID) +
		fmt.Sprintf("OBR|1||%s|HR^心率||%s\r", controlID, timestamp) +
		"OBX|1|NM|HR^心率||75|bpm|60-100|N\r" +
		"\x1C\x0D"
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
