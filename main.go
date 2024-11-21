package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"pkg/core/app"
	"pkg/core/database"
	"strings"

	"hl7/services"
	"hl7/utils"

	"github.com/spf13/cast"
)

var DB = database.Mysql

func main() {
	app.ConfigInit()
	database.Setup("mysql")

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
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("exception recover %v", r)
			sendAckMessage(cast.ToString(r), conn)
		}
		err := conn.Close()
		if err != nil {
			return
		}
	}()
	fmt.Printf("Connected to: %s\n", conn.RemoteAddr().String())
	hl7Service := services.NewHL7Service()
	// scanner := bufio.NewScanner(conn)
	reader := bufio.NewReader(conn)
	decoder := utils.NewDecoder(reader)
	messages, err := decoder.Decode()
	if err != nil {
		sendAckMessage(err.Error(), conn)
		log.Print(err)
	}

	if len(messages) > 0 {
		if err := hl7Service.Locality(messages); err != nil {
			sendAckMessage(err.Error(), conn)
			log.Println(err)
			return
		}
		for _, parsedMessage := range messages {
			fmt.Println("消息ID: " + parsedMessage.MSH.ControlID)
			fmt.Println("版本ID: " + parsedMessage.MSH.VersionID)
			fmt.Println("查询类型: " + parsedMessage.MSH.MessageType)
			fmt.Println("确认状态: " + parsedMessage.MSA.AcknowledgmentCode)
			msg := `MSH|^~\&|||||||ACK^|%s|%s|%s` + "\r" + `MSA|AA|%s||` + "\r"
			msg = fmt.Sprintf(msg, parsedMessage.MSH.ControlID, parsedMessage.MSH.ProcessingID, parsedMessage.MSH.VersionID, parsedMessage.MSH.ControlID)
			sendAckMessage(msg, conn)
		}
	}
}

func sendAckMessage(msg string, conn net.Conn) (err error) {
	// 	msg := `MSH|^~\&||||||ACK^|%s|%s|%s\r
	// MSA|AA|%s||\r`
	// 发送 ACK 响应
	if !strings.HasSuffix(msg, "\r") {
		msg = msg + "\r"
	}
	_, err = conn.Write([]byte(msg))
	if err != nil {
		fmt.Println("Error sending ACK:", err)
		return
	}
	fmt.Println("ACK sent.")
	fmt.Println(msg)
	return
}
