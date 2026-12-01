package protocol

import (
	"encoding/json"
	"errors"
)

const (
	MaxMessageBytes  = 16 * 1024
	TypeMap          = "map"
	TypeFrame        = "frame"
	TypeStatus       = "status"
	TypeEXP          = "exp"
	TypeRune         = "rune"
	TypeVerification = "verification"
	TypeZone         = "zone"
	TypeClientState  = "client_state"
	TypeTeamJoined   = "team_joined"
	TypeRopeProgress = "rope_party_progress"
	// TypeGain 由服务端根据 EXP 增量汇总后推给查看端，设备端不会上报这类消息。
	TypeGain     = "gain"
	TypeSnapshot = "snapshot"
)

// 归一化坐标允许的浮点误差。客户端由像素换算而来，边界上会有微小偏差。
const normalizedEpsilon = 1e-6

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Platform struct {
	ID     string  `json:"id"`
	Points []Point `json:"points"`
}

type Rope struct {
	ID      string  `json:"id"`
	X       float64 `json:"x"`
	TopY    float64 `json:"topY"`
	BottomY float64 `json:"bottomY"`
}

type Portal struct {
	ID    string `json:"id"`
	Point Point  `json:"point"`
	Type  string `json:"type"`
}

type MapPayload struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	AspectRatio float64    `json:"aspectRatio"`
	Platforms   []Platform `json:"platforms"`
	Ropes       []Rope     `json:"ropes"`
	Portals     []Portal   `json:"portals"`
}

type FramePayload struct {
	Player     *Point  `json:"player"`
	Teammates  []Point `json:"teammates"`
	Others     []Point `json:"others"`
	SourceFPS  float64 `json:"sourceFPS"`
	CapturedAt int64   `json:"capturedAt"`
}

type StatusPayload struct {
	Online  bool   `json:"online"`
	Message string `json:"message"`
}

type ClientStatePayload struct {
	Mode    string `json:"mode"`
	Running bool   `json:"running"`
}

type ClientCommand struct {
	Type            string   `json:"type"`
	Action          string   `json:"action"`
	Reason          string   `json:"reason,omitempty"`
	TeamID          int64    `json:"teamId,omitempty"`
	EventID         string   `json:"eventId,omitempty"`
	Event           string   `json:"event,omitempty"`
	MessageID       string   `json:"messageId,omitempty"`
	IsLeader        bool     `json:"isLeader,omitempty"`
	FirstCreation   bool     `json:"firstCreation,omitempty"`
	RoleName        string   `json:"roleName,omitempty"`
	TargetRoleName  string   `json:"targetRoleName,omitempty"`
	CycleID         int64    `json:"cycleId,omitempty"`
	ReceiptID       string   `json:"receiptId,omitempty"`
	InviteRoleNames []string `json:"inviteRoleNames,omitempty"`
}

type TeamJoinedPayload struct {
	TeamID    int64  `json:"teamId"`
	RoleName  string `json:"roleName"`
	ReceiptID string `json:"receiptId"`
}

type RopePartyProgressPayload struct {
	TeamID    int64  `json:"teamId"`
	CycleID   int64  `json:"cycleId,omitempty"`
	EventID   string `json:"eventId,omitempty"`
	MessageID string `json:"messageId,omitempty"`
	Event     string `json:"event"`
	RoleName  string `json:"roleName,omitempty"`
	ReceiptID string `json:"receiptId,omitempty"`
}

type EXPPayload struct {
	CurrentEXP        *int64   `json:"currentEXP"`
	Percent           *float64 `json:"percent"`
	Confidence        *float64 `json:"confidence"`
	RecognitionMethod string   `json:"recognitionMethod,omitempty"`
	Status            string   `json:"status"`
	RecognizedAt      int64    `json:"recognizedAt"`
}

// RunePayload 描述客户端对「符文诅咒提示横幅」的识别结果。
// Detected 为 true 表示画面上仍挂着紫色符文提示，需要尽快解除。
type RunePayload struct {
	Detected   bool     `json:"detected"`
	Confidence *float64 `json:"confidence"`
	DetectedAt int64    `json:"detectedAt"`
}

// VerificationPayload 描述客户端对「寻找透明图形」鼠标跟随验证弹窗的识别结果。
type VerificationPayload struct {
	Detected   bool     `json:"detected"`
	Confidence *float64 `json:"confidence"`
	DetectedAt int64    `json:"detectedAt"`
}

// ZoneRect 是归一化的安全区矩形，原点在小地图左上角，四个值都在 0~1。
//
// 客户端按「基准点为中心 + 长宽」配置，上报前换算成左上角加宽高，
// 这样网页拿到就能直接画框，不用再关心中心点语义。
type ZoneRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (r ZoneRect) valid() bool {
	if r.Width <= 0 || r.Height <= 0 {
		return false
	}
	if r.X < -normalizedEpsilon || r.Y < -normalizedEpsilon {
		return false
	}
	return r.X+r.Width <= 1+normalizedEpsilon && r.Y+r.Height <= 1+normalizedEpsilon
}

// ZonePayload 描述 Mac 端对「角色是否离开安全区」的判定结果。
// Outside 为 true 表示黄点已经跑出矩形范围，需要报警。
// Rect 为空表示安全区已被取消，网页应停止画框。
type ZonePayload struct {
	Outside    bool      `json:"outside"`
	Rect       *ZoneRect `json:"rect"`
	DetectedAt int64     `json:"detectedAt"`
}

// GainPayload 是服务端汇总后的经验获取量，极简模式会伪装成流量与资源包用量。
// Inflow10m / Outflow1h 分别是最近 10 分钟、1 小时的正增量之和；
// TotalUsage 跨多次启动累积，可手动清零；DailyUsage 按北京时间自然日累计，午夜清零。
type GainPayload struct {
	Inflow10m  int64 `json:"inflow10m"`
	Outflow1h  int64 `json:"outflow1h"`
	TotalUsage int64 `json:"totalUsage"`
	DailyUsage int64 `json:"dailyUsage"`
	SampledAt  int64 `json:"sampledAt"`
}

type Envelope struct {
	Type     string          `json:"type"`
	Sequence uint64          `json:"sequence"`
	Payload  json.RawMessage `json:"payload"`
}

type Snapshot struct {
	Type         string              `json:"type"`
	Online       bool                `json:"online"`
	Connected    bool                `json:"connected"`
	ClientState  *ClientStatePayload `json:"clientState,omitempty"`
	Map          json.RawMessage     `json:"map,omitempty"`
	Frame        json.RawMessage     `json:"frame,omitempty"`
	Status       json.RawMessage     `json:"status,omitempty"`
	EXP          json.RawMessage     `json:"exp,omitempty"`
	Rune         json.RawMessage     `json:"rune,omitempty"`
	Verification json.RawMessage     `json:"verification,omitempty"`
	Zone         json.RawMessage     `json:"zone,omitempty"`
	Gain         json.RawMessage     `json:"gain,omitempty"`
	UpdatedAt    int64               `json:"updatedAt"`
}

func ValidateEnvelope(message []byte) (Envelope, error) {
	if len(message) == 0 || len(message) > MaxMessageBytes {
		return Envelope{}, errors.New("message size is invalid")
	}
	var envelope Envelope
	if err := json.Unmarshal(message, &envelope); err != nil {
		return Envelope{}, errors.New("invalid JSON message")
	}
	switch envelope.Type {
	case TypeMap:
		var payload MapPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil || payload.ID == "" || payload.Name == "" {
			return Envelope{}, errors.New("invalid map payload")
		}
	case TypeFrame:
		var payload FramePayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid frame payload")
		}
		if payload.Player != nil && !validPoint(*payload.Player) {
			return Envelope{}, errors.New("invalid player point")
		}
		for _, point := range append(payload.Teammates, payload.Others...) {
			if !validPoint(point) {
				return Envelope{}, errors.New("invalid marker point")
			}
		}
	case TypeStatus:
		var payload StatusPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid status payload")
		}
	case TypeEXP:
		var payload EXPPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid EXP payload")
		}
		hasReading := payload.CurrentEXP != nil || payload.Percent != nil || payload.Confidence != nil
		if hasReading && (payload.CurrentEXP == nil || payload.Percent == nil || payload.Confidence == nil) {
			return Envelope{}, errors.New("incomplete EXP payload")
		}
		if payload.CurrentEXP != nil && (*payload.CurrentEXP < 0 ||
			*payload.Percent < 0 || *payload.Percent > 100 ||
			*payload.Confidence < 0 || *payload.Confidence > 1) {
			return Envelope{}, errors.New("invalid EXP values")
		}
	case TypeRune:
		var payload RunePayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid rune payload")
		}
		if payload.DetectedAt <= 0 {
			return Envelope{}, errors.New("invalid rune timestamp")
		}
		if payload.Confidence != nil && (*payload.Confidence < 0 || *payload.Confidence > 1) {
			return Envelope{}, errors.New("invalid rune confidence")
		}
		if !payload.Detected && payload.Confidence != nil {
			return Envelope{}, errors.New("cleared rune must not carry confidence")
		}
	case TypeVerification:
		var payload VerificationPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid verification payload")
		}
		if payload.DetectedAt <= 0 {
			return Envelope{}, errors.New("invalid verification timestamp")
		}
		if payload.Confidence != nil && (*payload.Confidence < 0 || *payload.Confidence > 1) {
			return Envelope{}, errors.New("invalid verification confidence")
		}
		if !payload.Detected && payload.Confidence != nil {
			return Envelope{}, errors.New("cleared verification must not carry confidence")
		}
	case TypeZone:
		var payload ZonePayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid zone payload")
		}
		if payload.DetectedAt <= 0 {
			return Envelope{}, errors.New("invalid zone timestamp")
		}
		if payload.Rect != nil && !payload.Rect.valid() {
			return Envelope{}, errors.New("invalid zone rect")
		}
		// 报警必须带上矩形，否则网页无从判断跑出了哪个范围。
		if payload.Outside && payload.Rect == nil {
			return Envelope{}, errors.New("zone breach must carry the rect")
		}
	case TypeClientState:
		var payload ClientStatePayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return Envelope{}, errors.New("invalid client state payload")
		}
		switch payload.Mode {
		case "dead", "live", "follow_heal", "monitor", "temple", "emulator", "taunt", "super_prayer":
		default:
			return Envelope{}, errors.New("invalid client mode")
		}
	case TypeTeamJoined:
		var payload TeamJoinedPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil ||
			payload.TeamID <= 0 || len([]rune(payload.RoleName)) == 0 || len([]rune(payload.RoleName)) > 24 ||
			(len(payload.ReceiptID) > 0 && (len(payload.ReceiptID) < 8 || len(payload.ReceiptID) > 64)) {
			return Envelope{}, errors.New("invalid team joined payload")
		}
	case TypeRopeProgress:
		var payload RopePartyProgressPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil || payload.TeamID <= 0 ||
			(len(payload.ReceiptID) > 0 && (len(payload.ReceiptID) < 8 || len(payload.ReceiptID) > 64)) ||
			(len(payload.EventID) > 0 && (len(payload.EventID) < 8 || len(payload.EventID) > 64)) ||
			(len(payload.MessageID) > 0 && (len(payload.MessageID) < 8 || len(payload.MessageID) > 64)) {
			return Envelope{}, errors.New("invalid rope party progress payload")
		}
		switch payload.Event {
		case "party_commands_finished", "team_joined", "buff_due":
			if payload.CycleID != 0 || payload.RoleName != "" || payload.EventID != "" && payload.Event == "buff_due" {
				return Envelope{}, errors.New("invalid rope party event")
			}
		case "invite_boss_ack", "boss_joined", "cast_buffs_ack", "buff_finished",
			"all_buffs_finished_ack", "rebuild_command_ack", "rebuild_finished":
			if payload.EventID == "" || payload.CycleID != 0 || payload.RoleName != "" {
				return Envelope{}, errors.New("invalid rope party cycle event")
			}
		case "boss_invite_status":
			if payload.EventID == "" || payload.CycleID != 0 {
				return Envelope{}, errors.New("invalid boss invite status")
			}
		// Legacy events remain parseable during the rolling client upgrade. The
		// API ignores them instead of touching the removed runtime tables.
		case "team_created", "team_disbanded", "boss_cycle_disbanded", "buff_completed", "boss_kicked", "invitation_sent":
			if payload.Event == "invitation_sent" && len([]rune(payload.RoleName)) == 0 {
				return Envelope{}, errors.New("invalid invited role name")
			}
		default:
			return Envelope{}, errors.New("invalid rope party progress event")
		}
	default:
		return Envelope{}, errors.New("unsupported message type")
	}
	return envelope, nil
}

func validPoint(point Point) bool {
	return point.X >= 0 && point.X <= 1 && point.Y >= 0 && point.Y <= 1
}
