package webhook

import "github.com/2mf8/Better-Bot-Go/dto"

// ReadyHandler 可以处理 ws 的 ready 事件
var ReadyHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSReadyData)

// ErrorNotifyHandler 当 ws 连接发生错误的时候，会回调，方便使用方监控相关错误
// 比如 reconnect invalidSession 等错误，错误可以转换为 bot.Err
var ErrorNotifyHandler func(err error)

// PlainEventHandler 透传handler
var PlainEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, message []byte) error

// CheckEventHandler 消息前置检测
var CheckEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, message []byte) bool

// InteractionEventHandler 互动事件 handler
var InteractionEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSInteractionData) error

var GroupAtMessageEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupATMessageData) error

var GroupMessageEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMessageData) error

var GroupMemberAddHander func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMemberAddData) error

var GroupMemberRemoveHander func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMemberRemoveData) error

var C2CMessageEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSC2CMessageData) error

var GroupAddRobotEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupAddRobotData) error

var GroupDelRobotEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupDelRobotData) error

var GroupMsgRejectEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMsgRejectData) error

var GroupMsgReceiveEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMsgReceiveData) error

var FriendAddEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendAddData) error

var FriendDelEventHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendDelData) error

var C2CMsgRejectHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendMsgRejectData) error

var C2CMsgReceiveHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendMsgReveiceData) error

var GroupJoinRequestHandler func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupJoinRequestData) error

var GroupBotProactiveMsgChangeHandle func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotProactiveMsgChangeData) error

var GroupBotRecvScopeChangeHandle func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotRecvScopeChangeData) error

var GroupBotPermissionChangeHandle func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotPermissionChangeData) error

var GroupMemberRoleChangeHandle func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMemberRoleChangeData) error

func init() {
	// ReadyHandler 可以处理 ws 的 ready 事件
	ReadyHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSReadyData) {}

	// ErrorNotifyHandler 当 ws 连接发生错误的时候，会回调，方便使用方监控相关错误
	// 比如 reconnect invalidSession 等错误，错误可以转换为 bot.Err
	ErrorNotifyHandler = func(err error) {}

	// PlainEventHandler 透传handler
	PlainEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, message []byte) error {
		return nil
	}

	// CheckEventHandler 消息前置检测
	CheckEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, message []byte) bool {
		return false
	}

	// InteractionEventHandler 互动事件 handler
	InteractionEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSInteractionData) error {
		return nil
	}

	GroupAtMessageEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupATMessageData) error {
		return nil
	}

	GroupMessageEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMessageData) error {
		return nil
	}

	C2CMessageEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSC2CMessageData) error {
		return nil
	}

	GroupAddRobotEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupAddRobotData) error {
		return nil
	}

	GroupDelRobotEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupDelRobotData) error {
		return nil
	}

	GroupMsgRejectEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMsgRejectData) error {
		return nil
	}

	GroupMsgReceiveEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMsgReceiveData) error {
		return nil
	}

	FriendAddEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendAddData) error {
		return nil
	}

	FriendDelEventHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendDelData) error {
		return nil
	}

	C2CMsgRejectHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendMsgRejectData) error {
		return nil
	}

	C2CMsgReceiveHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSFriendMsgReveiceData) error {
		return nil
	}

	GroupJoinRequestHandler = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupJoinRequestData) error {
		return nil
	}

	GroupBotProactiveMsgChangeHandle = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotProactiveMsgChangeData) error {
		return nil
	}

	GroupBotRecvScopeChangeHandle = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotRecvScopeChangeData) error {
		return nil
	}

	GroupBotPermissionChangeHandle = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupBotPermissionChangeData) error {
		return nil
	}

	GroupMemberRoleChangeHandle = func(appid string, bot *BotHeaderInfo, event *dto.WSPayload, data *dto.WSGroupMemberRoleChangeData) error {
		return nil
	}
}
