package main

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHL7TempFiles 读取 hl7_temp 目录中的所有 .hl7 文件并推送给 8086 服务
func TestHL7TempFiles(t *testing.T) {
	hl7TempDir := "./hl7_temp"

	// 读取目录中的所有文件
	files, err := ioutil.ReadDir(hl7TempDir)
	if err != nil {
		t.Fatalf("Failed to read hl7_temp directory: %v", err)
	}

	// 过滤出 .hl7 文件
	var hl7Files []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".hl7") {
			hl7Files = append(hl7Files, file.Name())
		}
	}

	if len(hl7Files) == 0 {
		t.Fatalf("No .hl7 files found in %s directory", hl7TempDir)
	}

	log.Printf("Found %d .hl7 files to process", len(hl7Files))

	// TCP 服务端地址
	serverAddress := "127.0.0.1:8086"

	// 逐个处理每个 .hl7 文件
	for i, fileName := range hl7Files {
		log.Printf("Processing file %d/%d: %s", i+1, len(hl7Files), fileName)

		// 读取文件内容
		filePath := filepath.Join(hl7TempDir, fileName)
		content, err := readHL7File(filePath)
		if err != nil {
			log.Printf("Failed to read file %s: %v", fileName, err)
			continue
		}

		// 发送到服务器
		err = sendHL7Message(serverAddress, content)
		if err != nil {
			log.Printf("Failed to send file %s: %v", fileName, err)
			continue
		}

		log.Printf("Successfully sent file: %s", fileName)

		// 添加短暂延迟，避免过快发送
		time.Sleep(100 * time.Millisecond)
	}
}

// readHL7File 读取 HL7 文件内容并格式化
func readHL7File(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" { // 跳过空行
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	// 将所有行用 \r 连接，并添加 HL7 消息的开始和结束标记
	hl7Content := strings.Join(lines, "\r")

	// 添加 HL7 消息的开始符 (VT) 和结束符 (FS + CR)
	hl7Message := "\v" + hl7Content + "\x1C" + "\r"

	return hl7Message, nil
}

// sendHL7Message 发送 HL7 消息到指定服务器
func sendHL7Message(serverAddress, message string) error {
	// 连接 TCP 服务器
	conn, err := net.Dial("tcp", serverAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %v", err)
	}
	defer conn.Close()

	// 发送消息
	_, err = conn.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("failed to send message: %v", err)
	}

	// 接收服务端响应
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\r')
	if err != nil {
		log.Printf("Warning: Failed to read response: %v", err)
		// 不将响应读取失败作为致命错误，因为有些服务器可能不发送响应
		return nil
	}

	log.Printf("Server response: %s", strings.TrimSpace(response))
	return nil
}

// TestSingleHL7File 测试单个 HL7 文件发送
func TestSingleHL7File(t *testing.T) {
	fileName := "1739942198350556.hl7" // 可以修改为要测试的具体文件名
	filePath := filepath.Join("./hl7_temp", fileName)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Skipf("Test file %s does not exist, skipping test", fileName)
		return
	}

	serverAddress := "127.0.0.1:8086"

	// 读取文件内容
	content, err := readHL7File(filePath)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", fileName, err)
	}

	log.Printf("File content length: %d bytes", len(content))

	// 发送到服务器
	err = sendHL7Message(serverAddress, content)
	if err != nil {
		t.Fatalf("Failed to send file %s: %v", fileName, err)
	}

	log.Printf("Successfully sent file: %s", fileName)
}

// BenchmarkHL7TempFiles 性能测试：批量发送 HL7 文件
func BenchmarkHL7TempFiles(b *testing.B) {
	hl7TempDir := "./hl7_temp"

	// 读取第一个 .hl7 文件作为测试数据
	files, err := ioutil.ReadDir(hl7TempDir)
	if err != nil {
		b.Fatalf("Failed to read hl7_temp directory: %v", err)
	}

	var testFile string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".hl7") {
			testFile = filepath.Join(hl7TempDir, file.Name())
			break
		}
	}

	if testFile == "" {
		b.Fatalf("No .hl7 files found in %s directory", hl7TempDir)
	}

	// 读取测试文件内容
	content, err := readHL7File(testFile)
	if err != nil {
		b.Fatalf("Failed to read test file: %v", err)
	}

	serverAddress := "127.0.0.1:8086"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := sendHL7Message(serverAddress, content)
		if err != nil {
			b.Fatalf("Failed to send message: %v", err)
		}
	}
}
