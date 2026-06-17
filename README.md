Tencent TTS for Legado Reader
===============================

基于腾讯语音合成API的[Legado(开源阅读)](https://github.com/gedoor/legado)TTS服务. 本项目实现了如下功能

1. 基于Legado的协议和腾讯云的语音合成API实现TTS功能
2. 自动切割句子, 并发请求请求腾讯云接口, 并在内存中合并最终的音频文件, 转换速度更快.
3. 支持调整朗读速度


基本配置
-----------------

### 服务配置

在当前目录创建`config.json`文件, 输入如下的JSON, 并填入腾讯云的`SecretId`和`SecretKey`.


```
{
    "secretId": "",
    "secretKey": "",
    "region": ""
}
```

可以在[腾讯云API秘钥管理](https://console.cloud.tencent.com/cam/capi)页面创建或查看秘钥信息. 

> 注意: 腾讯云推荐通过创建子账号的模式使用API秘钥. 即创建一个和当前账号关联的子账号, 并授予子账号最少的必要权限. 从而避免API秘钥泄露产生重大安全风险.



### Legado配置

在Legado的朗读功能的设置页面上新增一个朗读引擎, 在URL部分输入如下内容

```
http://192.168.1.8:8000/tts,
{
    "method": "POST",
    "body": {
        "chat_name": "501000",
        "text": "{{speakText}}",
        "speed": "{{speakSpeed}}"
    }
}
```

其中`chat_name`是一个可调整的参数, 用于决定朗读的音色, 详细取值可参考腾讯云的[音色列表](https://cloud.tencent.com/document/product/1073/92668)

> 注意: 以上配置中的IP地址(192.168.1.8)需要替换为部署本服务的机器的IP地址. 


服务启动
-------------

### 服务器端部署

本项目纯Go实现, 因此仅需要编译并启动项目即可

```
go build && ./legado-tts-tencent
```

可以将这个项目部署到局域网的NAS中, 从而在局域网使用. 由于此项目完全不包含鉴权逻辑, 因此不建议在公网使用. 如果没有NAS设备可以参考Android本地部署


### Android本地部署

GO语言原生支持编译为Android平台的可执行文件, 执行

```
GOOS=android GOARCH=arm64 go build
```

在手机上安装[Termux](https://github.com/termux/termux-app/releases), 启动ssh服务后可使用如下指令将可执行文件和配置文件复制到手机的`~/legado`目录下

```
scp -P 8022 ./legado-tts-tencent ./config.json @192.168.1.6:~/legado
```

在Termux中进入对应的目录下, 执行

```
./legado-tts-tencent
```

启动服务. 


腾讯云相关入口
-----------------

以下是一些腾讯云相关的入口, 以便于快速体验不同音色效果和查看使用费用

- [控制台体验入口](https://console.cloud.tencent.com/tts/complexaudio)
- [用量查询](https://console.cloud.tencent.com/tts)
- [费用列表](https://cloud.tencent.com/document/product/1073/34112)

参考项目
----------

感谢[freefrank/tts](https://github.com/freefrank/tts)项目提供的思路, 虽然实现上完全不同, 但这个项目让我确定我的这个项目在理论上是可行的.
