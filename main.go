package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"pkg/core/app"
	"pkg/core/database"

	"hl7/services"
	"hl7/utils"

	"github.com/spf13/cast"
)

var DB = database.Mysql

func main() {
	app.ConfigInit()
	database.Setup("mysql")
	database.Setup("oracle")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8086"
	}

	address := fmt.Sprintf("%s:%s", "0.0.0.0", port)

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Error starting TCP server: %v", err)
	}

	defer listener.Close()
	fmt.Printf("TCP Server listening on %s\n", address)

	// 接受设备连接
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v\n", err)
			continue
		}
		go process(conn)
	}
}

func process(conn net.Conn) {
	hl7Service := services.NewHL7Service()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("exception recover %v", r)
			hl7Service.ACK(cast.ToString(r), conn)
		}
		err := conn.Close()
		if err != nil {
			return
		}
	}()
	fmt.Printf("Connected to: %s\n", conn.RemoteAddr().String())
	reader := bufio.NewReader(conn)
	buffer := make([]byte, 1024) // 用于存储从 TCP 读取的数据
	var messageBuffer bytes.Buffer
	// reader := bufio.NewReader(d.r)
	for {
		n, err := reader.Read(buffer)
		if err != nil {
			break
		}
		data := buffer[:n]
		// 处理读取到的数据
		for _, b := range data {
			// hl7 协议标识开头
			// 重置缓冲区数据
			if b == 0x0B {
				messageBuffer.Reset() // 清空缓冲区，准备接收新消息
			}
			// 将字节添加到消息缓冲区
			messageBuffer.WriteByte(b)
			if len(messageBuffer.Bytes()) >= 2 {
				isEnd := bytes.HasSuffix(messageBuffer.Bytes(), []byte{0x1C, 0x0D})
				if isEnd {
					// 检测到 <FS><CR>，结束标志
					decoder := utils.NewDecoder(messageBuffer.Bytes())
					messages, err := decoder.Decode()
					if err != nil {
						// log.Print(err)
						hl7Service.ACK(err.Error(), conn)
					}

					if len(messages) > 0 {
						if err := hl7Service.Locality(messages); err != nil {
							hl7Service.ACK(err.Error(), conn)
							// log.Println(err)
							continue
						}
						for _, parsedMessage := range messages {
							fmt.Println("消息ID: " + parsedMessage.MSH.ControlID)
							fmt.Println("版本ID: " + parsedMessage.MSH.VersionID)
							fmt.Println("查询类型: " + parsedMessage.MSH.MessageType)
							fmt.Println("确认状态: " + parsedMessage.MSA.AcknowledgmentCode)
							// msg := `MSH|^~\&|||||||ACK^|%s|%s|%s` + "\r" + `MSA|AA|%s||` + "\r"
							// msg = fmt.Sprintf(msg, parsedMessage.MSH.ControlID, parsedMessage.MSH.ProcessingID, parsedMessage.MSH.VersionID, parsedMessage.MSH.ControlID)
							hl7Service.ACK(parsedMessage.NewAckInfo(), conn)
						}
					}
					messageBuffer.Reset()
					// return messageBuffer.Bytes(), nil
				}
			}
		}
	}
}
