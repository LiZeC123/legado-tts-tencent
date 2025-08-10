package main

import (
	"errors"
	"strconv"
)

type LegadoReq struct {
	Texts    []string
	ChatName int64
	Speed    int
}

func CreateLegadoReqFromMap(m map[string]string) (*LegadoReq, error) {
	text := m["text"]
	if text == "" {
		return nil, errors.New("text is empty")
	}

	nameStr := m["chat_name"]
	if nameStr == "" {
		return nil, errors.New("chat_name is empty")
	}

	speedStr := m["speed"]
	if speedStr == "" {
		return nil, errors.New("speed is empty")
	}

	chatName, err := strconv.Atoi(nameStr)
	if err != nil {
		return nil, err
	}

	speed, err := strconv.Atoi(speedStr)
	if err != nil {
		return nil, err
	}

	return &LegadoReq{
		Texts:    SplitText(text),
		ChatName: int64(chatName),
		Speed:    speed,
	}, nil
}


// 获取输出用的Req, 把文字部分截断, 缩短日志长度
func (r *LegadoReq) ToPrintReq() *LegadoReq {
	text := r.Texts
	if len(text) > 0 {
		text = text[:1]
	}

	return &LegadoReq{
		Texts: text,
		ChatName: r.ChatName,
		Speed: r.Speed,
	}
}


