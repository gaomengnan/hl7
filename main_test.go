package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"testing"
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
}
func TestMain(t *testing.T) {
	hl7()
}

func hl7() {
	// readRef()
	// return

	hl7mesgsub := `MSH|^~\&|C80||||20121113202904||ORU^R01|301211132029049096|P|2.6` + "\r" +
		`EVN|A04|20231030145221+0800|` + "\r" +
		`PID|||60000028||张三^名^中间名||20231030|M||1002-5|住址^^^^邮政编码||XXXXX：|XXXXX：|||||XXXXX：||||||||||||||||自定义1^自定义1名称|自定义2^自定义2名称||自定义3^自定义3名称|自定义4^自定义4名称` + "\r" +
		`PV1||I|XXXX^1^1^ADT Server^^^^^XX-XX-XX-00-00-XX-XX-XXRD#XX-XX-XX-XX-XX-XX-XX-XX|&&0|||^XXXX|^XXXX||||||||||N|XXXX|||||||||||||||||||||||自定义1^自定义1名称|自定义2^自定义2名称|20231030000000+0800||||||自定义3^自定义3名称||自定义4^自定义4名称` + "\r" +
		`OBR||||69952DC_DEV_MON_PT_PHYSIO_MULTI_PARAMDC|||20131213202904|` + "\r" +
		`OBX||NM|68060DC_ECG_HEART_RATE||169.0||||||F` + "\r" +
		`OBX||NM|68063DC_ATTR_PT_WEIGHT||59.0||||||F` + "\r" +
		`OBX||ST|2302NDRY_ATTR_PT_BLOOD_TYPE||AB||||||F` + "\r"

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
	hl7mesg = "\v" + `MSH|^~\&|||||20250219131638||ORU^R01|202502191316381630|P|2.4` + "\r" + 
	`PID|||605529||82´²ÕÅ^¾°É½|||M ` + "\r" + 
	`PV1||I|^^&1|0` + "\r" + 
	`OBR|||||||20250219131638` + "\r" + 
	`OBX||NM|110^HR||84|3001^bpmDIL|50^120||||F ` + "\r" + 
	`OBX||NM|115^PVC||-100|3001^bpmDIL|0^10||||F ` + "\r" + 
	`OBX||NM|112^ST1||-10000|3004^mvDIL|-20^20||||F ` + "\r" +
	`OBX||NM|113^ST2||-10000|3004^mvDIL|-20^20||||F `+"\r"+ 
	`OBX||NM|114^ST3||-10000|3004^mvDIL|-20^20||||F`+"\r"+ 
	`OBX||NM|128^STVaVF||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|127^STVaVL||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|126^STVaVR||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|120^STV1||-10000|3004^mvDIL|-20^20||||F` +"\r"+
	`OBX||NM|121^STV2||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|122^STV3||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|123^STV4||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|124^STV5||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|125^STV6||-10000|3004^mvDIL|-20^20||||F`+"\r"+
	`OBX||NM|111^RR||20|rpm|8^30||||F`+"\r"+
	`OBX||NM|170^T1||-1000|3000^CDIL|36^39||||F`+"\r"+
	`OBX||NM|171^T2||-1000|3000^CDIL|36^39||||F`+"\r"+
	`OBX||NM|172^TD||-1000|3000^CDIL|0^2||||F `+"\r"+
	`OBX||NM|150^SPO2||98|3003^%DIL|85^100||||F`+"\r"+
	`OBX||NM|151^PR||84|3001^bpmDIL|50^120||||F`+"\r"+
	`OBX||NM|2006^PATISPACE||0||||||F`+"\r"+
	`OBX||NM|2007^BLOODTYPE||5||||||F`+"\r"+
	`OBX||NM|2008^HEIGHT||0||||||F`+"\r"+
	`OBX||NM|2009^WEIGHT||0||||||F`+"\r"+
	`OBX||NM|2010^AGE||0||||||F^\` + "\x1C" + "\r"


	// MSH|^~\&|||||||ACK^|1301|P|2.6
	// 发送消息
	_, err = conn.Write([]byte(hl7mesg))
	if err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
	// time.Sleep(time.Second * 10)
	// log.Printf("Sent: %s", hl7mesg)

	// _, err = conn.Write([]byte(hl7mesg))
	// 	log.Fatalf("Failed to send message: %v", err)
	// if err != nil {
	// }

	// 接收服务端响应
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\r') // 假设服务器以换行符结尾
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}
	log.Printf("Server response: %s", response)
}

func BenchmarkHl7(b *testing.B) {
	for i := 0; i < b.N; i ++ {
		hl7()
	}
}
