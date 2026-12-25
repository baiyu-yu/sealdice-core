//nolint:testpackage
package dice

import (
	"testing"
	"time"

	"github.com/sealdice/botgo/dto"
)

const officialQQC2CNudgePayload = `{
  "op": 0,
  "s": 3,
  "t": "C2C_MESSAGE_CREATE",
  "id": "C2C_MESSAGE_CREATE:xfcrh5t44gmgiw1hoyq82tled9zjpwctsctvkxqrncb3ifop7ft9skolij8yha",
  "d": {
    "author": {
      "id": "4516402D70A1F83B1453256AABCB9643",
      "union_openid": "4516402D70A1F83B1453256AABCB9643",
      "user_openid": "4516402D70A1F83B1453256AABCB9643",
      "username": "白鱼"
    },
    "content": "白鱼戳了戳你",
    "id": "ROBOT1.0_wnA1QLK11AF0yJ1I4uEE-ge7v3ariJxJl4COuH3bVm0pgcmwZn.Jngxo-FiUiw9P",
    "message_type": 104,
    "nudge": {
      "action": "戳一戳",
      "from": {
        "id": "4516402D70A1F83B1453256AABCB9643",
        "union_openid": "4516402D70A1F83B1453256AABCB9643",
        "user_openid": "4516402D70A1F83B1453256AABCB9643",
        "username": "白鱼"
      },
      "to": {
        "id": "8AF0619ADE31945351149836D6EECE28",
        "union_openid": "8AF0619ADE31945351149836D6EECE28",
        "user_openid": "8AF0619ADE31945351149836D6EECE28",
        "username": "超级测试姬"
      }
    },
    "timestamp": "2026-12-25T22:23:42+08:00"
  }
}`

const officialQQGroupNudgePayload = `{
  "op": 0,
  "s": 4,
  "t": "GROUP_AT_MESSAGE_CREATE",
  "d": {
    "author": {
      "member_openid": "member-from",
      "username": "白鱼"
    },
    "content": "白鱼戳了戳你",
    "id": "ROBOT1.0_group-nudge",
    "message_type": 104,
    "group_openid": "group-open-id",
    "nudge": {
      "action": "戳一戳",
      "from": {"id": "member-from", "member_openid": "member-from", "username": "白鱼"},
      "to": {"id": "member-to", "member_openid": "member-to", "username": "超级测试姬"}
    },
    "timestamp": "2026-12-25T22:23:42+08:00"
  }
}`

const officialQQNormalMessagePayload = `{
  "op": 0,
  "s": 5,
  "t": "C2C_MESSAGE_CREATE",
  "d": {
    "author": {"id": "user-1", "user_openid": "user-1", "username": "白鱼"},
    "content": "你好",
    "id": "ROBOT1.0_normal",
    "message_type": 0,
    "timestamp": "2026-12-25T22:23:42+08:00"
  }
}`

func newOfficialQQNudgeTestPayload(raw string) *dto.WSPayload {
	return &dto.WSPayload{RawMessage: []byte(raw)}
}

func TestOfficialQQNudgeC2C(t *testing.T) {
	pa := &PlatformAdapterOfficialQQ{
		UIN:      "10000",
		botID:    "8AF0619ADE31945351149836D6EECE28",
		EndPoint: &EndPointInfo{UserID: formatDiceIDOfficialQQ("10000")},
	}
	payload := newOfficialQQNudgeTestPayload(officialQQC2CNudgePayload)

	nudge := parseOfficialQQNudge(payload)
	if nudge == nil {
		t.Fatal("parseOfficialQQNudge() = nil, want nudge")
	}
	msg, poke, ok := pa.convertOfficialQQNudge(payload, nudge, true, "")
	if !ok {
		t.Fatal("convertOfficialQQNudge() ok = false, want true")
	}

	senderID := formatDiceIDOfficialQQUserOpenID("10000", "4516402D70A1F83B1453256AABCB9643")
	if poke.SenderID != senderID {
		t.Errorf("SenderID = %q, want %q", poke.SenderID, senderID)
	}
	if poke.TargetID != formatDiceIDOfficialQQ("10000") {
		t.Errorf("TargetID = %q, want bot endpoint ID", poke.TargetID)
	}
	if !poke.IsPrivate {
		t.Error("IsPrivate = false, want true")
	}
	if poke.GroupID != "" {
		t.Errorf("GroupID = %q, want empty", poke.GroupID)
	}
	if msg.MessageType != "private" {
		t.Errorf("MessageType = %q, want private", msg.MessageType)
	}
	if msg.Platform != "OpenQQ" {
		t.Errorf("Platform = %q, want OpenQQ", msg.Platform)
	}
	if msg.Sender.UserID != senderID {
		t.Errorf("Sender.UserID = %q, want %q", msg.Sender.UserID, senderID)
	}
	if msg.Sender.Nickname != "白鱼" {
		t.Errorf("Sender.Nickname = %q, want 白鱼", msg.Sender.Nickname)
	}
	if msg.Message != "白鱼戳了戳你" {
		t.Errorf("Message = %q, want 白鱼戳了戳你", msg.Message)
	}
	if msg.RawID != "ROBOT1.0_wnA1QLK11AF0yJ1I4uEE-ge7v3ariJxJl4COuH3bVm0pgcmwZn.Jngxo-FiUiw9P" {
		t.Errorf("RawID = %q", msg.RawID)
	}
	wantTime, err := time.Parse(time.RFC3339, "2026-12-25T22:23:42+08:00")
	if err != nil {
		t.Fatal(err)
	}
	if msg.Time != wantTime.Unix() {
		t.Errorf("Time = %d, want %d", msg.Time, wantTime.Unix())
	}
}

func TestOfficialQQNudgeGroup(t *testing.T) {
	pa := &PlatformAdapterOfficialQQ{
		UIN:      "10000",
		botID:    "member-to",
		EndPoint: &EndPointInfo{UserID: formatDiceIDOfficialQQ("10000")},
	}
	payload := newOfficialQQNudgeTestPayload(officialQQGroupNudgePayload)

	nudge := parseOfficialQQNudge(payload)
	if nudge == nil {
		t.Fatal("parseOfficialQQNudge() = nil, want nudge")
	}
	msg, poke, ok := pa.convertOfficialQQNudge(payload, nudge, false, "group-open-id")
	if !ok {
		t.Fatal("convertOfficialQQNudge() ok = false, want true")
	}

	wantGroupID := formatDiceIDOfficialQQGroupOpenID("10000", "group-open-id")
	if poke.GroupID != wantGroupID {
		t.Errorf("GroupID = %q, want %q", poke.GroupID, wantGroupID)
	}
	if poke.SenderID != formatDiceIDOfficialQQMemberOpenID("10000", "group-open-id", "member-from") {
		t.Errorf("SenderID = %q", poke.SenderID)
	}
	if poke.TargetID != formatDiceIDOfficialQQ("10000") {
		t.Errorf("TargetID = %q, want bot endpoint ID", poke.TargetID)
	}
	if poke.IsPrivate {
		t.Error("IsPrivate = true, want false")
	}
	if msg.MessageType != "group" {
		t.Errorf("MessageType = %q, want group", msg.MessageType)
	}
	if msg.GroupID != wantGroupID {
		t.Errorf("GroupID = %q, want %q", msg.GroupID, wantGroupID)
	}
}

func TestOfficialQQNudgeMissingParts(t *testing.T) {
	pa := &PlatformAdapterOfficialQQ{UIN: "10000", botID: "bot", EndPoint: &EndPointInfo{UserID: formatDiceIDOfficialQQ("10000")}}

	payload := newOfficialQQNudgeTestPayload(`{"op":0,"d":{"nudge":{"action":"戳一戳","from":{"user_openid":"u1"}}}}`)
	nudge := parseOfficialQQNudge(payload)
	if nudge == nil {
		t.Fatal("parseOfficialQQNudge() = nil, want partial nudge")
	}
	if _, _, ok := pa.convertOfficialQQNudge(payload, nudge, true, ""); ok {
		t.Error("convertOfficialQQNudge() ok = true for nudge without target")
	}

	if _, _, ok := pa.convertOfficialQQNudge(payload, nudge, false, ""); ok {
		t.Error("convertOfficialQQNudge() ok = true for group nudge without group id")
	}
}

func TestOfficialQQNonNudgeNotParsed(t *testing.T) {
	payload := newOfficialQQNudgeTestPayload(officialQQNormalMessagePayload)
	if nudge := parseOfficialQQNudge(payload); nudge != nil {
		t.Errorf("parseOfficialQQNudge() = %#v, want nil", nudge)
	}
}
