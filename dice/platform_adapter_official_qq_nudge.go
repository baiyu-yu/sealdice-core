package dice

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/sealdice/botgo/dto"
	"github.com/tidwall/gjson"

	"sealdice-core/dice/events"
)

// officialQQNudgeUser 是 QQ 官方戳一戳事件里的用户信息。
// 单聊事件使用 user_openid，群聊事件使用 member_openid；id、union_openid 作为兜底。
type officialQQNudgeUser struct {
	ID           string `json:"id"`
	UnionOpenID  string `json:"union_openid"`
	UserOpenID   string `json:"user_openid"`
	MemberOpenID string `json:"member_openid"`
	Username     string `json:"username"`
}

type officialQQNudgePayload struct {
	Action string               `json:"action"`
	From   *officialQQNudgeUser `json:"from"`
	To     *officialQQNudgeUser `json:"to"`
}

func (u *officialQQNudgeUser) openID(isPrivate bool) string {
	if u == nil {
		return ""
	}
	var candidates []string
	if isPrivate {
		candidates = []string{u.UserOpenID, u.ID, u.UnionOpenID, u.MemberOpenID}
	} else {
		candidates = []string{u.MemberOpenID, u.ID, u.UserOpenID, u.UnionOpenID}
	}
	for _, candidate := range candidates {
		if candidate = strings.TrimSpace(candidate); candidate != "" {
			return candidate
		}
	}
	return ""
}

func officialQQEventData(event *dto.WSPayload) gjson.Result {
	if event == nil || len(event.RawMessage) == 0 {
		return gjson.Result{}
	}
	return logFWField(gjson.ParseBytes(event.RawMessage), "d", "data")
}

// parseOfficialQQNudge 从事件原始数据中读取戳一戳信息。
// QQ 官方机器人把戳一戳放在普通消息事件中（message_type=104），
// botgo 当前的 DTO 没有该字段，因此直接解析 RawMessage。
func parseOfficialQQNudge(event *dto.WSPayload) *officialQQNudgePayload {
	data := officialQQEventData(event)
	if !data.Exists() {
		return nil
	}
	nudge := data.Get("nudge")
	if !nudge.IsObject() {
		return nil
	}
	var parsed officialQQNudgePayload
	if err := json.Unmarshal([]byte(nudge.Raw), &parsed); err != nil {
		return nil
	}
	return &parsed
}

func (pa *PlatformAdapterOfficialQQ) officialQQNudgeUserID(openID string, isPrivate bool, groupOpenID string) string {
	openID = strings.TrimSpace(openID)
	if openID == "" {
		return ""
	}
	// 机器人自身的 openid 与账号 UIN 不同，需要归一化为端点 ID。
	// 内置戳一戳扩展通过 TargetID == EndPoint.UserID 判断是否在戳机器人。
	if pa.botID != "" && openID == pa.botID {
		if pa.EndPoint != nil && pa.EndPoint.UserID != "" {
			return pa.EndPoint.UserID
		}
		if pa.UIN != "" {
			return formatDiceIDOfficialQQ(pa.UIN)
		}
	}
	if isPrivate {
		return formatDiceIDOfficialQQUserOpenID(pa.UIN, openID)
	}
	return formatDiceIDOfficialQQMemberOpenID(pa.UIN, groupOpenID, openID)
}

// convertOfficialQQNudge 将戳一戳信息转换为标准消息和 PokeEvent。
func (pa *PlatformAdapterOfficialQQ) convertOfficialQQNudge(
	event *dto.WSPayload,
	nudge *officialQQNudgePayload,
	isPrivate bool,
	groupOpenID string,
) (*Message, *events.PokeEvent, bool) {
	if nudge == nil || nudge.From == nil || nudge.To == nil {
		return nil, nil, false
	}
	fromOpenID := nudge.From.openID(isPrivate)
	toOpenID := nudge.To.openID(isPrivate)
	if fromOpenID == "" || toOpenID == "" {
		return nil, nil, false
	}

	messageType := "private"
	groupID := ""
	if !isPrivate {
		groupOpenID = strings.TrimSpace(groupOpenID)
		if groupOpenID == "" {
			return nil, nil, false
		}
		messageType = "group"
		groupID = formatDiceIDOfficialQQGroupOpenID(pa.UIN, groupOpenID)
	}

	senderID := pa.officialQQNudgeUserID(fromOpenID, isPrivate, groupOpenID)
	targetID := pa.officialQQNudgeUserID(toOpenID, isPrivate, groupOpenID)

	msg := &Message{
		MessageType: messageType,
		GroupID:     groupID,
		Sender: SenderBase{
			UserID:   senderID,
			Nickname: strings.TrimSpace(nudge.From.Username),
		},
		Platform: "OpenQQ",
	}
	if data := officialQQEventData(event); data.Exists() {
		msg.Message = data.Get("content").String()
		msg.RawID = data.Get("id").String()
		if stamp := data.Get("timestamp"); stamp.Exists() {
			if t, err := time.Parse(time.RFC3339, stamp.String()); err == nil {
				msg.Time = t.Unix()
			}
		}
	}

	poke := &events.PokeEvent{
		GroupID:   groupID,
		SenderID:  senderID,
		TargetID:  targetID,
		IsPrivate: isPrivate,
	}
	return msg, poke, true
}

// handleOfficialQQNudge 检查事件是否为戳一戳，是则派发 PokeEvent 并返回 true。
// 返回 true 时调用方不应再把事件里的占位文案当作普通聊天消息处理。
func (pa *PlatformAdapterOfficialQQ) handleOfficialQQNudge(event *dto.WSPayload, isPrivate bool, groupOpenID string) bool {
	nudge := parseOfficialQQNudge(event)
	if nudge == nil {
		return false
	}

	s := pa.EndPoint.Session
	log := s.Parent.Logger
	msg, poke, ok := pa.convertOfficialQQNudge(event, nudge, isPrivate, groupOpenID)
	if !ok {
		log.Warnf("official qq: 戳一戳事件缺少发送者或接收者信息，已忽略")
		return true
	}
	log.Debugf("official qq: 收到戳一戳事件: sender=%s target=%s group=%s private=%v",
		poke.SenderID, poke.TargetID, poke.GroupID, poke.IsPrivate)

	go func() {
		defer ErrorLogAndContinue(s.Parent)
		s.OnPoke(CreateTempCtx(pa.EndPoint, msg), poke)
	}()
	return true
}
