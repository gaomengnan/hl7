package services

import (
	"bufio"
	"os"
	"strings"
	"sync"

	"github.com/spf13/cast"
)

var (
	references []ReferenceModel
	once       sync.Once
)

type References struct {
	r []ReferenceModel
}

func (r *References) Find(textCode string) string {
	for _, item := range r.r {
		_v, ok := item["Text code (OBX-3.2)"]
		if ok && cast.ToString(_v) == textCode {
			return cast.ToString(item["Label"])
		}
	}

	return ""
}

type ReferenceModel map[string]interface{}

func GetReferences() *References {
	once.Do(func() {
		var err error
		references, err = readRef()
		if err != nil {
			panic(err)
		}
	})
	return &References{r: references}
}

func readRef() ([]ReferenceModel, error) {
	f, err := os.Open("./references.txt")
	if err != nil {
		return nil, err
	}

	defer f.Close()
	scaneer := bufio.NewScanner(f)

	index := 0
	var headers []string
	maps := make([]ReferenceModel, 0)

	for scaneer.Scan() {
		line := scaneer.Text() // 获取当前行内容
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
		return nil, err
	}
	return maps, nil
}
