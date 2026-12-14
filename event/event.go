package event

import (
	"encoding/json"

	"github.com/2mf8/Better-Bot-Go/dto"
	"github.com/tidwall/gjson" // 由于回包的 d 类型不确定，gjson 用于从回包json中提取 d 并进行针对性的解析
)

var eventParseFuncMap = map[dto.OPCode]map[dto.EventType]eventParseFunc{
	dto.WSDispatchEvent: {
		dto.EventInteractionCreate: interactionHandler,

		dto.EventGroupATMessageCreate: groupAtMessageHandler,
		dto.EventGroupMessageCreate:   groupMessageHandler,
		dto.EventC2CMessageCreate:     c2cMessageHandle,

		dto.EventGroupAddRobot:   groupAddRobotHandle,
		dto.EventGroupDelRobot:   groupDelRobotHandle,
		dto.EventGroupMsgReject:  groupMsgRejectHandle,
		dto.EventGroupMsgReceive: groupMsgReceiveHandle,

		dto.EventGroupMemberAdd:    groupMemberAddHandle,
		dto.EventGroupMemberRemove: groupMemberReomveHandle,
		dto.EventGroupJoinRequest:  groupJoinRequestHandle,

		dto.EventFriendAdd:     friendAddHandle,
		dto.EventFriendDel:     friendDelHandle,
		dto.EventC2CMsgReject:  c2cMsgRejectHandle,
		dto.EventC2CMsgReceive: c2cMsgReceiveHandle,

		dto.EventGroupBotPermissionChange:   groupBotPermissionChangeHandle,
		dto.EventGroupBotProactiveMsgChange: groupBotProactiveMsgChangeHandle,
		dto.EventGroupBotRecvScopeChange:    groupBotRecvScopeChangeHandle,
		dto.EventGroupMemberRoleChange:      groupMemberRoleChange,
	},
}

type eventParseFunc func(appid string, event *dto.WSPayload, message []byte) error

// ParseAndHandle 处理回调事件
func ParseAndHandle(appid string, payload *dto.WSPayload) error {
	// 指定类型的 handler
	if (DefaultHandlers.Check != nil) && DefaultHandlers.Check(appid, payload, payload.RawMessage) == false {
		return nil
	}
	if h, ok := eventParseFuncMap[payload.OPCode][payload.Type]; ok {
		return h(appid, payload, payload.RawMessage)
	}
	// 透传handler，如果未注册具体类型的 handler，会统一投递到这个 handler
	if DefaultHandlers.Plain != nil {
		return DefaultHandlers.Plain(appid, payload, payload.RawMessage)
	}
	return nil
}

// ParseData 解析数据
func ParseData(message []byte, target interface{}) error {
	data := gjson.Get(string(message), "d")
	err := json.Unmarshal([]byte(data.String()), target)
	return err
}

// ParseData 解析数据
func GetId(message []byte) string {
	data := gjson.Get(string(message), "id")
	return data.String()
}

func interactionHandler(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSInteractionData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	data.ID = GetId(message)
	if DefaultHandlers.Interaction != nil {
		return DefaultHandlers.Interaction(appid, payload, data)
	}
	return nil
}

func groupAtMessageHandler(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupATMessageData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupAtMessage != nil {
		return DefaultHandlers.GroupAtMessage(appid, payload, data)
	}
	return nil
}

func groupMessageHandler(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMessageData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMessage != nil {
		return DefaultHandlers.GroupMessage(appid, payload, data)
	}
	return nil
}

func groupMemberAddHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMemberAddData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMemberAdd != nil {
		return DefaultHandlers.GroupMemberAdd(appid, payload, data)
	}
	return nil
}

func groupMemberReomveHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMemberRemoveData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMemberRemove != nil {
		return DefaultHandlers.GroupMemberRemove(appid, payload, data)
	}
	return nil
}

func groupJoinRequestHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupJoinRequestData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupJoinRequest != nil {
		return DefaultHandlers.GroupJoinRequest(appid, payload, data)
	}
	return nil
}

func c2cMessageHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSC2CMessageData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.C2CMessage != nil {
		return DefaultHandlers.C2CMessage(appid, payload, data)
	}
	return nil
}

func groupAddRobotHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupAddRobotData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupAddRobot != nil {
		return DefaultHandlers.GroupAddRobot(appid, payload, data)
	}
	return nil
}

func groupDelRobotHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupDelRobotData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupDelRobot != nil {
		return DefaultHandlers.GroupDelRobot(appid, payload, data)
	}
	return nil
}

func groupMsgRejectHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMsgRejectData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMsgReject != nil {
		return DefaultHandlers.GroupMsgReject(appid, payload, data)
	}
	return nil
}

func groupMsgReceiveHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMsgReceiveData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMsgReceive != nil {
		return DefaultHandlers.GroupMsgReceive(appid, payload, data)
	}
	return nil
}

func friendAddHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSFriendAddData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.FriendAdd != nil {
		return DefaultHandlers.FriendAdd(appid, payload, data)
	}
	return nil
}

func friendDelHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSFriendDelData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.FriendDel != nil {
		return DefaultHandlers.FriendDel(appid, payload, data)
	}
	return nil
}

func c2cMsgRejectHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSFriendMsgRejectData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.C2CMsgReject != nil {
		return DefaultHandlers.C2CMsgReject(appid, payload, data)
	}
	return nil
}

func c2cMsgReceiveHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSFriendMsgReveiceData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.C2CMsgReceive != nil {
		return DefaultHandlers.C2CMsgReceive(appid, payload, data)
	}
	return nil
}

func groupBotProactiveMsgChangeHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupBotProactiveMsgChangeData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupBotProactiveMsgChange != nil {
		return DefaultHandlers.GroupBotProactiveMsgChange(appid, payload, data)
	}
	return nil
}

func groupBotRecvScopeChangeHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupBotRecvScopeChangeData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupBotRecvScopeChange != nil {
		return DefaultHandlers.GroupBotRecvScopeChange(appid, payload, data)
	}
	return nil
}

func groupBotPermissionChangeHandle(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupBotPermissionChangeData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupBotPermissionChange != nil {
		return DefaultHandlers.GroupBotPermissionChange(appid, payload, data)
	}
	return nil
}

func groupMemberRoleChange(appid string, payload *dto.WSPayload, message []byte) error {
	data := &dto.WSGroupMemberRoleChangeData{}
	if err := ParseData(message, data); err != nil {
		return err
	}
	if DefaultHandlers.GroupMemberRoleChange != nil {
		return DefaultHandlers.GroupMemberRoleChange(appid, payload, data)
	}
	return nil
}
