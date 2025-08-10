package main

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tts "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tts/v20190823"
)

var client = initClient()

func initClient() *tts.Client {
	config, err := LoadConfig()
	if err != nil {
		panic(err)
	}

	prof := profile.NewClientProfile()
	c, err := tts.NewClient(common.NewCredential(config.SecretId, config.SecretKey), config.Region, prof)
	if err != nil {
		panic(err)
	}

	return c
}

func hash(text string) *string {
	i := md5.New()
	i.Write([]byte(text))
	bytes := i.Sum(nil)
	v := fmt.Sprintf("%x", bytes)
	return &v
}

func convert(text string, chatName int64, speed int) ([]byte, error) {
	req := tts.NewTextToVoiceRequest()
	req.Text = &text
	req.SessionId = hash(text)
	req.VoiceType = &chatName
	req.Speed = parseSpeed(speed)

	rsp, err := client.TextToVoice(req)
	if err != nil {
		return nil, err
	}

	bytes, err := base64.StdEncoding.DecodeString(*rsp.Response.Audio)
	if err != nil {
		return nil, err
	}

	return bytes, nil
}

func parseSpeed(i int) *float64 {
	v := float64(0)

	// 从Legado的速度转换为腾讯云TTS的速度
	// Legoda速度默认为10 取值范围为 [5, 50] 腾讯云默认速度为0, 取值范围为[-2, 6]
	// 因此做一个简单的分段线性映射即可
	if i < 10 {
		v = float64(i)*2/5 - 4
	} else {
		v = float64(i)*3/20 - 1.5
	}

	return &v
}
