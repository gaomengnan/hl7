package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func readRef() {
	f, err := os.Open("./refences.txt")
	if err != nil {
		panic(err)
	}

	defer f.Close()
	scaneer := bufio.NewScanner(f)

	index := 0
	var headers []string
	maps := make([]map[string]interface{}, 0)

	for scaneer.Scan() {
		line := scaneer.Text() // 获取当前行内容
		// fmt.Println("============")
		// fmt.Println(line)
		// fmt.Println("============")
		columns := strings.Split(line, "\t")
		if index == 0 {
			headers = columns
			index++
			continue
		}

		if len(columns) != len(headers) {
			continue
		}
		// fmt.Printf("%v", len(columns))

		tmp := make(map[string]interface{}, 0)

		for i, col := range columns {
			tmp[headers[i]] = col
		}
		maps = append(maps, tmp)
		index++
	}
	// 检查读取是否出错
	if err := scaneer.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}


	fmt.Println(maps[0])
}

func TestMain(t *testing.T) {
	readRef()
	return

	hl7mesgsub := `MSH|^~\&|C80||||20121113202904||ORU^R01|301211132029049056|P|2.6` + "\r" +
		`EVN|A04|20231030145221+0800|` + "\r" +
		`PID|||60000028||张三^名^中间名||20231030|M||1002-5|住址^^^^邮政编码||XXXXX：|XXXXX：|||||XXXXX：||||||||||||||||自定义1^自定义1名称|自定义2^自定义2名称||自定义3^自定义3名称|自定义4^自定义4名称` + "\r" +
		`PV1||I|XXXX^1^1^ADT Server^^^^^XX-XX-XX-00-00-XX-XX-XX^MRD#XX-XX-XX-XX-XX-XX-XX-XX|&&0|||^XXXX|^XXXX||||||||||N|XXXX|||||||||||||||||||||||自定义1^自定义1名称|自定义2^自定义2名称|20231030000000+0800||||||自定义3^自定义3名称||自定义4^自定义4名称` + "\r" +
		`OBR||||69952^MDC_DEV_MON_PT_PHYSIO_MULTI_PARAM^MDC|||20131213202904|` + "\r" +
		`OBX||NM|68060^MDC_ATTR_PT_HEIGHT||169.0||||||F` + "\r" +
		`OBX||NM|68063^MDC_ATTR_PT_WEIGHT||59.0||||||F` + "\r" +
		`OBX||ST|2302^MNDRY_ATTR_PT_BLOOD_TYPE||AB||||||F` + "\r"
	hl7mesg := "\v" + hl7mesgsub + "\x1C" + "\r"
	// _ = hl7mesg

	// TCP 服务端地址
	serverAddress := "127.0.0.1:8086" // 替换为实际服务器地址和端口

	// 连接 TCP 服务器
	conn, err := net.Dial("tcp", serverAddress)
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	defer conn.Close()
	log.Printf("Connected to server %s", serverAddress)

	// 固定的消息
	// hl7mesg = `MSH|^~\&|AccMgr|1|||20050110045504||ADT^A08|599102|P|2.3|||` + "\r" + `MSA|AA|201211132029049055||` + "\r"

	// MSH|^~\&|||||||ACK^|1301|P|2.6

	// 发送消息
	_, err = conn.Write([]byte(hl7mesg))
	if err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
	time.Sleep(time.Second * 10)
	log.Printf("Sent: %s", hl7mesg)

	_, err = conn.Write([]byte(hl7mesg))
	if err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}

	// 接收服务端响应
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\r') // 假设服务器以换行符结尾
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}
	log.Printf("Server response: %s", response)
}
