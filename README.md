# Better-Bot-Go简介

QQ机器人，官方 GOLANG SDK。

[![Go Reference](https://pkg.go.dev/badge/github.com/2mf8/Better-Bot-Go.svg)](https://pkg.go.dev/github.com/2mf8/Better-Bot-Go)

# [QQ交流群 677742758](https://qm.qq.com/q/okWktIaAqk)

<details>

<summary><font size="4">已完成功能/开发计划列表</font></summary>

### **登录**

- [x] 登录

### **消息类型**
- [x] 文本
- [x] 图片
- [x] 语音
- [x] MarkDown
- [x] KeyBoard
- [x] TuWen
- [ ] 表情
- [x] At
- [x] 回复
- [ ] 长消息(仅群聊/私聊)
- [ ] 链接分享
- [ ] 小程序(暂只支持RAW)
- [x] 短视频
- [ ] 合并转发
- [ ] 群文件(上传与接收信息)

### **群聊**

- [x] 收发群消息
- [x] 获取群基本信息
- [x] 获取机器人在群内状态
- [x] 获取机器人主动消息开关变更信息
- [x] 获取机器人接收消息范围变更信息
- [x] 获取机器人管理员权限变更信息
- [x] 获取群成员角色变更信息
- [x] 获取群公告
- [x] 入群申请列表拉取
- [x] 入群申请审批
- [x] 查询群禁言状态
- [x] 设置群成员禁言
- [x] 入群自动审批
- [x] 群成员管理
- [x] 机器人加群通知
- [x] 机器人离群通知
- [x] 群接收机器人主动消息通知
- [x] 群拒绝机器人主动消息通知
- [x] 机器人撤回自己在2分钟内的消息
- [x] 机器人获取群成员列表

### **C2C**

- [x] 收发C2C消息
- [x] 机器人加好友通知
- [x] 机器人删好友通知
- [x] 接收机器人消息通知
- [x] 拒绝机器人消息通知
- [x] 机器人撤回自己在2分钟内的消息
- [x] 获取机器人详情
- [x] 获取用户基本信息
- [x] 生成分享链接
- [x] 自定义菜单与指令面板

</details>

## 注：因频道功能不常用，该分支已去除频道相关内容

## Better-Bot-Go WebSocket 方式使用
## [QQ交流群 677742758](https://qm.qq.com/q/okWktIaAqk)

### 配置文件说明
```json
{
	"apps": {
		"app_id1": {
			"qq": 1000000000,
			"app_id": 100000000, 
			"token": "已废弃",
			"app_secret": "app_secret",
			"is_sandbox": false,
			"wss_addr": ""
		},
		"app_id2": {
			"qq": 1000000001,
			"app_id": 100000001,
			"token": "已废弃",
			"app_secret": "app_secret",
			"is_sandbox": false,
			"wss_addr": ""
		}
	},
	"is_open": true
}
```

上述 `app_id1` 即为 `100000000` ,根据需要改为你自己的

一个账号只要 `app_id2` 相关配置删除即可

`ss_addr` 、 `is_open` 为 `SDK` 通用配置项，这里不用考虑

```golang
package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	bot "github.com/2mf8/Better-Bot-Go"
	"github.com/2mf8/Better-Bot-Go/dto"
	"github.com/2mf8/Better-Bot-Go/dto/keyboard"
	"github.com/2mf8/Better-Bot-Go/event"
	v1 "github.com/2mf8/Better-Bot-Go/openapi/v1"
	"github.com/2mf8/Better-Bot-Go/token"
	"github.com/2mf8/Better-Bot-Go/webhook"
	"github.com/2mf8/Better-Bot-Go/websocket2"
)

func main() {
	webhook.InitLog()
	ctx := context.Background()
	as := webhook.ReadSetting()
	for _, v := range as.Apps {
		atr := v1.GetAccessToken(fmt.Sprintf("%v", v.AppId), v.AppSecret)
		iat, err := strconv.Atoi(atr.ExpiresIn)
		if err == nil && atr.AccessToken != "" {
			aei := time.Now().Unix() + int64(iat)
			token := token.BotToken(v.AppId, atr.AccessToken, string(token.TypeQQBot))
			if v.IsSandBox {
				api := bot.NewSandboxOpenAPI(token).WithTimeout(3 * time.Second)
				wsInfo, err := api.WS(ctx, nil, "")
				if err != nil {
					log.Fatalln(err)
				}
				intent := websocket2.RegisterHandlers(MessageEventHandler(), interaction())
				go bot.NewSessionManager().Start(wsInfo, api.Token(), &intent)
				go bot.AuthAcessAdd(fmt.Sprintf("%v", v.AppId), &bot.AccessToken{AccessToken: atr.AccessToken, ExpiresIn: aei, Api: api, AppSecret: v.AppSecret, IsSandBox: v.IsSandBox, Appid: v.AppId})
			} else {
				api := bot.NewOpenAPI(token).WithTimeout(3 * time.Second)
				wsInfo, err := api.WS(ctx, nil, "")
				if err != nil {
					log.Fatalln(err)
				}
				intent := websocket2.RegisterHandlers(MessageEventHandler(), interaction())
				go bot.NewSessionManager().Start(wsInfo, api.Token(), &intent)
				go bot.AuthAcessAdd(fmt.Sprintf("%v", v.AppId), &bot.AccessToken{AccessToken: atr.AccessToken, ExpiresIn: aei, Api: api, AppSecret: v.AppSecret, IsSandBox: v.IsSandBox, Appid: v.AppId})
			}
		}
		time.Sleep(time.Millisecond * 100)
	}
	select {}
}

func MessageEventHandler() event.GroupMessageEventHandler {
	return func(event *dto.WSPayload, data *dto.WSGroupMessageData) error {
		newMsg := &dto.GroupMessageToCreate{
			Content: "测试成功",
			MsgType: dto.C2CMsgTypeText,
			MsgID:   data.MsgId,
			MsgSeq:  4,
		}
		SendApi(botId).PostGroupMessage(context.Background(), data.GroupId, newMsg)
		return nil
	}
}

func interaction() event.InteractionEventHandler {
	return func(appid string, event *dto.WSPayload, data *dto.WSInteractionData) error {
		fmt.Println("测试日志", appid, event, data)
		interactionId := strings.ReplaceAll(data.ID, "INTERACTION_CREATE:", "")
		bot.SendApi(appid).PutInteraction(context.Background(), interactionId, &dto.InteractionRespReq{Code: 0})
		return nil
	}
}
```

## Better-Bot-Go WebHook 方式使用
### 由原来的 [Go-QQ-SDK](https://github.com/2mf8/Go-QQ-SDK) 迁移过来。

### 可以基于快速开发包快速开发机器人。

快速开发包下载 [GoSDK](https://2mf8.cn/GoSDK.zip)

### 已支持正向 WebSocket ,正向 WebSocket 地址为 `wss://你的域名:端口/websocket` , 程序启动默认启用。

示例 `wss://fw1009zb5979.vicp.fun:443/websocket`

## 对应的 WebSocket 客户端地址 [Bot-Client-Go](https://github.com/2mf8/Bot-Client-Go) ,欢迎大家使用。


### 一、如何使用

#### 1.回调地址配置

#### is_open 为 true 时, 服务端只需要关注 port, cert_file 和 cert_key
https://你的域名:端口/qqbot/你的应用appid/你的应用app_secret

示例 `https://fw1009zb5979.vicp.fun:443/qqbot/101981675/hjksdfhi3jkslfjlksdfjksejkdjk`

#### is_open 为 false 时
https://你的域名:端口/qqbot/你的应用appid

示例 `https://fw1009zb5979.vicp.fun:443/qqbot/101981675`

#### 2.配置文件填写（支持多账号）

默认配置文件为
```
{
	"apps": {
		"123456": {
			"qq": 123456,
			"app_id": 123456,
			"token": "你的AppToken",
			"app_secret": "你的AppSecret"
			"is_sandbox": true,
			"wss_addr": "你的wss地址，服务端不用管"
		}
	},
	"port": 8443,
	"cert_file": "ssl证书文件路径",
	"cert_key": "ssl证书密钥"
	"is_open": true
}
```
多账号

```
{
	"apps": {
		"5123456": {
			"qq": 123456,
			"app_id": 5123456,
			"token": "你的AppToken",
			"app_secret": "你的AppSecret"
			"is_sandbox": true,
			"wss_addr": "你的wss地址，服务端不用管"
		},
		"7234567": {
			"qq": 234567,
			"app_id": 7234567,
			"token": "你的AppToken",
			"app_secret": "你的AppSecret"
			"is_sandbox": true,
			"wss_addr": "你的wss地址，服务端不用管"
		}
	},
	"port": 8443,
	"cert_file": "ssl证书文件路径",
	"cert_key": "ssl证书密钥"
	"is_open": true
}
```

#### 3.请求 openapi 接口，操作资源

```golang
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	bot1 "github.com/2mf8/Better-Bot-Go"
	"github.com/2mf8/Better-Bot-Go/dto"
	v1 "github.com/2mf8/Better-Bot-Go/openapi/v1"
	"github.com/2mf8/Better-Bot-Go/token"
	"github.com/2mf8/Better-Bot-Go/webhook"
	log "github.com/sirupsen/logrus"
)

func main() {
	ctx := context.WithValue(context.Background(), "key", "value")
	webhook.InitLog()
	as := webhook.ReadSetting()
	for _, v := range as.Apps {
		atr := v1.GetAccessToken(fmt.Sprintf("%v", v.AppId), v.AppSecret)
		iat, err := strconv.Atoi(atr.ExpiresIn)
		if err == nil && atr.AccessToken != "" {
			aei := time.Now().Unix() + int64(iat)
			token := token.BotToken(v.AppId, atr.AccessToken, string(token.TypeQQBot))
			if v.IsSandBox {
				api := bot1.NewSandboxOpenAPI(token).WithTimeout(3 * time.Second)
				go bot1.AuthAcessAdd(fmt.Sprintf("%v", v.AppId), &bot1.AccessToken{AccessToken: atr.AccessToken, ExpiresIn: aei, Api: api, AppSecret: v.AppSecret, IsSandBox: v.IsSandBox, Appid: v.AppId})
			} else {
				api := bot1.NewOpenAPI(token).WithTimeout(3 * time.Second)
				go bot1.AuthAcessAdd(fmt.Sprintf("%v", v.AppId), &bot1.AccessToken{AccessToken: atr.AccessToken, ExpiresIn: aei, Api: api, AppSecret: v.AppSecret, IsSandBox: v.IsSandBox, Appid: v.AppId})
			}
		}
		time.Sleep(time.Millisecond * 100)
	}
	b, _ := json.Marshal(as)
	fmt.Println("配置", string(b))
	webhook.GroupAtMessageEventHandler = func(appid string, bot *webhook.BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupATMessageData) error {
		fmt.Println(bot.XBotAppid, data.GroupId, data.Content)
		if len(data.Attachments) > 0 {
			log.Infof(`BotId(%s) GroupId(%s) UserId(%s) <- %s <image id="%s">`, bot.XBotAppid[0], data.GroupId, data.Author.UserId, data.Content, data.Attachments[0].URL)
		} else {
			log.Infof("BotId(%s) GroupId(%s) UserId(%s) <- %s", bot.XBotAppid[0], data.GroupId, data.Author.UserId, data.Content)
		}
		if strings.TrimSpace(data.Content) == "测试" {
			bot1.SendApi(bot.XBotAppid[0]).PostGroupMessage(ctx, data.GroupId, &dto.GroupMessageToCreate{
				Content: "成功",
				MsgID:   data.MsgId,
				MsgType: 0,
			})
		}
		return nil
	}
	webhook.C2CMessageEventHandler = func(appid string, bot *webhook.BotHeaderInfo, event *dto.WSPayload, data *dto.WSC2CMessageData) error {
		b, _ := json.Marshal(event)
		fmt.Println(bot.XBotAppid, string(b), data.Content)
		return nil
	}
	webhook.MessageEventHandler = func(bot *webhook.BotHeaderInfo, event *dto.WSPayload, data *dto.WSMessageData) error {
		b, _ := json.Marshal(event)
		fmt.Println(bot.XBotAppid, string(b), data.Content)
		return nil
	}
	webhook.InitGin(as.IsOpen)
	select {}
}
```