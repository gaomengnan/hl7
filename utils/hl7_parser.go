package utils

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"hl7/models"
	// pkglog "pkg/core/log"

	"github.com/spf13/cast"
	// "go.uber.org/zap"
)

const (
	bufCap  = 1024 * 100
	eof     = rune(0)
	endMsg  = '\x0A'
	segTerm = '\x0D'
	escape  = '\\'
)

type Decoder struct {
	r io.Reader
	bytes []byte
}

func NewDecoder(reader []byte) *Decoder {
	return &Decoder{bytes: reader}
}

func (d *Decoder) ReadHl7Buf() ([]byte, error) {
	buffer := make([]byte, 1024) // 用于存储从 TCP 读取的数据
	var messageBuffer bytes.Buffer
	reader := bufio.NewReader(d.r)
	for {
		n, err := reader.Read(buffer)
		if err != nil {
			break
		}
		data := buffer[:n]
		// 处理读取到的数据
		for _, b := range data {
			// 将字节添加到消息缓冲区
			messageBuffer.WriteByte(b)
			if b == 0x0B {
				messageBuffer.Reset() // 清空缓冲区，准备接收新消息
			}
			if len(messageBuffer.Bytes()) >= 2 {
				isEnd := bytes.HasSuffix(messageBuffer.Bytes(), []byte{0x1C, 0x0D})
				if isEnd {
					// 检测到 <FS><CR>，结束标志
					return messageBuffer.Bytes(), nil
				}
			}
		}
	}
	// 返回完整的 HL7 消息
	return nil, nil
}

// Split will split a set of HL7 messages
//
//	\x0b MESSAGE \x1c\x0d
func (d *Decoder) Split(buf []byte) [][]byte {
	msgSep := []byte{'\x1c', '\x0d'}
	msgSplits := bytes.Split(buf, msgSep)
	var msgRes [][]byte
	for _, msg := range msgSplits {
		if len(msg) < 4 {
			continue
		}
		msg = bytes.TrimLeft(msg, "\x0b")
		msgRes = append(msgRes, msg)
	}
	return msgRes
}

func parse(val []rune) (segments []string, err error) {
	r := strings.NewReader(string(val))
	i := 0
	ii := 0
	for {
		ch, _, err := r.ReadRune()
		if err != nil {
			ch = eof
		}
		ii++
		switch {
		case ch == eof || (ch == endMsg && false):
			// just for safety: cannot reproduce this on windows
			safeIndexs := map[bool]int{true: len(val), false: ii}[ii > len(val)]
			v := val[i:safeIndexs]
			if len(v) > 4 { // seg name + field sep
				// seg := Segment{Value: v}
				// seg.parse(&m.Delimeters)
				// m.Segments = append(m.Segments, seg)

				seg := strings.TrimPrefix(string(v), "\n")
				segments = append(segments, seg)
			}
			return segments, nil
		case ch == segTerm:
			seg := val[i : ii-1]
			segTrim := strings.TrimPrefix(string(seg), "\n")
			segments = append(segments, segTrim)
			// seg.parse(&m.Delimeters)
			// m.Segments = append(m.Segments, seg)
			i = ii
		case ch == escape:
			ii++
			r.ReadRune()
		}
	}
}

func saveFile(content string) {
	path := "./hl7_temp"
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		fmt.Printf("Directory does not exist, creating: %s\n", path)
		err := os.MkdirAll(path, os.ModePerm) // MkdirAll 递归创建目录
		if err != nil {
			fmt.Println("failed to create directory: %w", err)
		}
	}
	// 解析 HL7 消息
	timeSeq := time.Now().UnixMicro()
	// 打开或创建文件
	file, err := os.OpenFile(path+"/"+cast.ToString(timeSeq)+".hl7", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	_, err = file.WriteString(content)
	if err != nil {
		log.Fatalf("Failed to write to file: %v", err)
	}
	defer file.Close()
}


func (d *Decoder) Decode() (out []*models.HL7Message, err error) {
	// buf, err := d.ReadHl7Buf()
	// if err != nil {
	// 	return nil, err
	// }
	buf := d.bytes
	// pkglog.Logger.Info("Receive RawData: ", zap.String("buffer", string(buf)))
	// saveFile(string(buf))
	buffs := d.Split(buf)
	if len(buffs) == 0 {
		return nil, fmt.Errorf("no HL7 messages found in the buffer")
	}

	for _, bf := range buffs {
		val := []rune(strings.Trim(string(bf), "\n\r\x1c\x0b"))

		if len(val) < 8 {
			return nil, errors.New("invalid message length less than 8 bytes")
		}
		if string(val[:3]) != "MSH" {
			return nil, fmt.Errorf("invalid message: Missing MSH segment -> %v", val[:3])
		}
		secs, err := parse(val)
		if err != nil {
			return nil, err
		}
		hl7 := models.HL7Message{}
		err = parseHL7Message(secs, &hl7)
		if err != nil {
			return nil, err
		}
		out = append(out, &hl7)
	}

	return
}

// 通用解析函数

func parseHL7Message(segments []string, dest interface{}) error {
	v := reflect.ValueOf(dest).Elem()
	t := v.Type()

	// 遍历目标结构体的字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		hl7Tag := field.Tag.Get("hl7")
		if hl7Tag == "" {
			continue
		}

		// 如果字段是切片类型（支持重复段）
		if v.Field(i).Kind() == reflect.Slice {
			elemType := v.Field(i).Type().Elem() // 获取切片元素类型
			for _, segment := range segments {
				if strings.HasPrefix(segment, hl7Tag) {
					// 创建切片元素的新实例
					elemPtr := reflect.New(elemType)
					if err := parseSegment(segment, elemPtr.Interface()); err != nil {
						return fmt.Errorf("failed to parse segment %s: %w", hl7Tag, err)
					}

					// 将解析的实例追加到切片
					v.Field(i).Set(reflect.Append(v.Field(i), elemPtr.Elem()))
				}
			}
		} else {
			// 处理单次出现的段
			for _, segment := range segments {
				if strings.HasPrefix(segment, hl7Tag) {
					if err := parseSegment(segment, v.Field(i).Addr().Interface()); err != nil {
						return fmt.Errorf("failed to parse segment %s: %w", hl7Tag, err)
					}
					break
				}
			}
		}
	}
	return nil
}

// 解析单个段到结构体
func parseSegment(segment string, dest interface{}) error {
	// 分割字段
	fields := strings.Split(segment, "|")

	// 获取目标结构体的值和类型
	v := reflect.ValueOf(dest).Elem()
	t := v.Type()

	// 遍历结构体字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		hl7Tag := field.Tag.Get("hl7")
		if hl7Tag == "" {
			continue
		}

		// 获取 HL7 字段索引
		index, err := strconv.Atoi(hl7Tag)
		if err != nil || index >= len(fields) {
			continue
		}

		// 设置字段值
		newV := fields[index]
		v.Field(i).SetString(newV)
	}
	return nil
}
