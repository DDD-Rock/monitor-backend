package protocol

import "testing"

func TestValidateEnvelopeRejectsOutOfRangePoint(t *testing.T) {
	message := []byte(`{"type":"frame","sequence":1,"payload":{"player":{"x":1.2,"y":0.5},"teammates":[],"others":[],"sourceFPS":30,"capturedAt":1}}`)
	if _, err := ValidateEnvelope(message); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateEnvelopeAcceptsFrame(t *testing.T) {
	message := []byte(`{"type":"frame","sequence":1,"payload":{"player":{"x":0.2,"y":0.5},"teammates":[],"others":[],"sourceFPS":30,"capturedAt":1}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeAcceptsEXP(t *testing.T) {
	message := []byte(`{"type":"exp","sequence":2,"payload":{"currentEXP":123456,"percent":42.125,"confidence":0.96,"recognitionMethod":"ppOCRv4","status":"已识别 EXP","recognizedAt":1}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeRejectsIncompleteEXP(t *testing.T) {
	message := []byte(`{"type":"exp","sequence":2,"payload":{"currentEXP":123456,"percent":null,"confidence":0.96,"status":"已识别 EXP","recognizedAt":1}}`)
	if _, err := ValidateEnvelope(message); err == nil {
		t.Fatal("expected incomplete EXP payload to be rejected")
	}
}

func TestValidateEnvelopeAcceptsRuneAlert(t *testing.T) {
	detected := []byte(`{"type":"rune","sequence":3,"payload":{"detected":true,"confidence":0.82,"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(detected); err != nil {
		t.Fatal(err)
	}

	cleared := []byte(`{"type":"rune","sequence":4,"payload":{"detected":false,"confidence":null,"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(cleared); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeRejectsMalformedRuneAlert(t *testing.T) {
	cases := map[string]string{
		"缺少时间戳":    `{"type":"rune","sequence":1,"payload":{"detected":true,"confidence":0.5,"detectedAt":0}}`,
		"置信度越界":    `{"type":"rune","sequence":1,"payload":{"detected":true,"confidence":1.4,"detectedAt":1769000000000}}`,
		"已解除却带置信度": `{"type":"rune","sequence":1,"payload":{"detected":false,"confidence":0.5,"detectedAt":1769000000000}}`,
	}
	for name, message := range cases {
		if _, err := ValidateEnvelope([]byte(message)); err == nil {
			t.Fatalf("expected %s 的符文消息被拒绝", name)
		}
	}
}

func TestValidateEnvelopeAcceptsMouseFollowVerification(t *testing.T) {
	detected := []byte(`{"type":"verification","sequence":5,"payload":{"detected":true,"confidence":0.91,"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(detected); err != nil {
		t.Fatal(err)
	}

	cleared := []byte(`{"type":"verification","sequence":6,"payload":{"detected":false,"confidence":null,"detectedAt":1769000005000}}`)
	if _, err := ValidateEnvelope(cleared); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeRejectsMalformedMouseFollowVerification(t *testing.T) {
	cases := map[string]string{
		"缺少时间戳":    `{"type":"verification","sequence":1,"payload":{"detected":true,"confidence":0.8,"detectedAt":0}}`,
		"置信度越界":    `{"type":"verification","sequence":1,"payload":{"detected":true,"confidence":1.2,"detectedAt":1769000000000}}`,
		"已解除却带置信度": `{"type":"verification","sequence":1,"payload":{"detected":false,"confidence":0.8,"detectedAt":1769000000000}}`,
	}
	for name, message := range cases {
		if _, err := ValidateEnvelope([]byte(message)); err == nil {
			t.Fatalf("expected %s 的鼠标跟随验证消息被拒绝", name)
		}
	}
}

func TestValidateEnvelopeAcceptsZone(t *testing.T) {
	breached := []byte(`{"type":"zone","sequence":5,"payload":{"outside":true,"rect":{"x":0.3,"y":0.25,"width":0.4,"height":0.3},"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(breached); err != nil {
		t.Fatal(err)
	}

	back := []byte(`{"type":"zone","sequence":6,"payload":{"outside":false,"rect":{"x":0.3,"y":0.25,"width":0.4,"height":0.3},"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(back); err != nil {
		t.Fatal(err)
	}

	// 安全区被取消：不再报警且不带矩形，网页据此停止画框。
	cleared := []byte(`{"type":"zone","sequence":7,"payload":{"outside":false,"rect":null,"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(cleared); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeAcceptsZoneRectTouchingTheEdges(t *testing.T) {
	// 铺满整张小地图是合法配置，浮点边界不应被误判越界。
	full := []byte(`{"type":"zone","sequence":8,"payload":{"outside":true,"rect":{"x":0,"y":0,"width":1,"height":1},"detectedAt":1769000000000}}`)
	if _, err := ValidateEnvelope(full); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEnvelopeRejectsMalformedZone(t *testing.T) {
	cases := map[string]string{
		"缺少时间戳":   `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":{"x":0.3,"y":0.3,"width":0.4,"height":0.4},"detectedAt":0}}`,
		"报警却没有矩形": `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":null,"detectedAt":1769000000000}}`,
		"矩形超出右边界": `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":{"x":0.8,"y":0.3,"width":0.4,"height":0.4},"detectedAt":1769000000000}}`,
		"矩形超出下边界": `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":{"x":0.3,"y":0.8,"width":0.4,"height":0.4},"detectedAt":1769000000000}}`,
		"矩形起点为负":  `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":{"x":-0.1,"y":0.3,"width":0.4,"height":0.4},"detectedAt":1769000000000}}`,
		"矩形宽度为零":  `{"type":"zone","sequence":1,"payload":{"outside":true,"rect":{"x":0.3,"y":0.3,"width":0,"height":0.4},"detectedAt":1769000000000}}`,
	}
	for name, message := range cases {
		if _, err := ValidateEnvelope([]byte(message)); err == nil {
			t.Fatalf("expected %s 的安全区消息被拒绝", name)
		}
	}
}

func TestValidateEnvelopeAcceptsClientState(t *testing.T) {
	message := []byte(`{"type":"client_state","sequence":1,"payload":{"mode":"follow_heal","running":true}}`)
	envelope, err := ValidateEnvelope(message)
	if err != nil {
		t.Fatalf("expected valid client state, got %v", err)
	}
	if envelope.Type != TypeClientState {
		t.Fatalf("expected %s, got %s", TypeClientState, envelope.Type)
	}
}

func TestValidateEnvelopeAcceptsTempleClientState(t *testing.T) {
	message := []byte(`{"type":"client_state","sequence":1,"payload":{"mode":"temple","running":true}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatalf("expected temple client state to remain connected, got %v", err)
	}
}

func TestValidateEnvelopeAcceptsEmulatorClientState(t *testing.T) {
	message := []byte(`{"type":"client_state","sequence":1,"payload":{"mode":"emulator","running":true}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatalf("expected emulator client state to remain connected, got %v", err)
	}
}

func TestValidateEnvelopeAcceptsTauntClientState(t *testing.T) {
	for _, message := range []string{
		`{"type":"client_state","sequence":1,"payload":{"mode":"taunt","running":true}}`,
		`{"type":"client_state","sequence":2,"payload":{"mode":"taunt","running":false}}`,
	} {
		if _, err := ValidateEnvelope([]byte(message)); err != nil {
			t.Fatalf("expected taunt client state to remain connected, got %v", err)
		}
	}
}

func TestValidateEnvelopeAcceptsSuperPrayerClientState(t *testing.T) {
	for _, message := range []string{
		`{"type":"client_state","sequence":1,"payload":{"mode":"super_prayer","running":true}}`,
		`{"type":"client_state","sequence":2,"payload":{"mode":"super_prayer","running":false}}`,
	} {
		if _, err := ValidateEnvelope([]byte(message)); err != nil {
			t.Fatalf("expected super prayer client state to remain connected, got %v", err)
		}
	}
}

func TestValidateEnvelopeRejectsUnknownClientMode(t *testing.T) {
	message := []byte(`{"type":"client_state","sequence":1,"payload":{"mode":"unknown","running":true}}`)
	if _, err := ValidateEnvelope(message); err == nil {
		t.Fatal("expected unknown client mode to be rejected")
	}
}

func TestValidateEnvelopeAcceptsTeamJoined(t *testing.T) {
	message := []byte(`{"type":"team_joined","sequence":2,"payload":{"teamId":7,"roleName":"测试角色","receiptId":"receipt-123"}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatalf("expected valid team joined receipt, got %v", err)
	}
}

func TestValidateEnvelopeAcceptsLegacyTeamJoinedWithoutReceipt(t *testing.T) {
	message := []byte(`{"type":"team_joined","sequence":2,"payload":{"teamId":7,"roleName":"测试角色"}}`)
	if _, err := ValidateEnvelope(message); err != nil {
		t.Fatalf("expected legacy team joined receipt to remain valid, got %v", err)
	}
}

func TestValidateEnvelopeRejectsInvalidTeamJoined(t *testing.T) {
	cases := []string{
		`{"type":"team_joined","sequence":2,"payload":{"teamId":0,"roleName":"测试角色","receiptId":"receipt-123"}}`,
		`{"type":"team_joined","sequence":2,"payload":{"teamId":7,"roleName":"","receiptId":"receipt-123"}}`,
		`{"type":"team_joined","sequence":2,"payload":{"teamId":7,"roleName":"测试角色","receiptId":"short"}}`,
	}
	for _, message := range cases {
		if _, err := ValidateEnvelope([]byte(message)); err == nil {
			t.Fatal("expected invalid team joined receipt to be rejected")
		}
	}
}

func TestValidateEnvelopeAcceptsRopePartyProgress(t *testing.T) {
	for _, message := range []string{
		`{"type":"rope_party_progress","sequence":1,"payload":{"teamId":7,"event":"party_commands_finished","messageId":"message-123"}}`,
		`{"type":"rope_party_progress","sequence":2,"payload":{"teamId":7,"event":"team_joined","eventId":"event-123","messageId":"message-124"}}`,
		`{"type":"rope_party_progress","sequence":3,"payload":{"teamId":7,"event":"team_created"}}`,
		`{"type":"rope_party_progress","sequence":3,"payload":{"teamId":7,"event":"team_created","receiptId":"receipt-123"}}`,
		`{"type":"rope_party_progress","sequence":4,"payload":{"teamId":7,"event":"invitation_sent","roleName":"队员甲"}}`,
		`{"type":"rope_party_progress","sequence":5,"payload":{"teamId":7,"event":"team_disbanded"}}`,
		`{"type":"rope_party_progress","sequence":6,"payload":{"teamId":7,"event":"buff_due","messageId":"message-125"}}`,
		`{"type":"rope_party_progress","sequence":7,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-126","event":"invite_boss_ack"}}`,
		`{"type":"rope_party_progress","sequence":7,"payload":{"teamId":7,"eventId":"event-123","event":"boss_invite_status","roleName":"invitation_sent"}}`,
		`{"type":"rope_party_progress","sequence":8,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-127","event":"boss_joined"}}`,
		`{"type":"rope_party_progress","sequence":9,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-128","event":"cast_buffs_ack"}}`,
		`{"type":"rope_party_progress","sequence":10,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-129","event":"buff_finished"}}`,
		`{"type":"rope_party_progress","sequence":11,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-130","event":"all_buffs_finished_ack"}}`,
		`{"type":"rope_party_progress","sequence":12,"payload":{"teamId":7,"eventId":"event-123","messageId":"message-131","event":"rebuild_finished"}}`,
		`{"type":"rope_party_progress","sequence":8,"payload":{"teamId":7,"cycleId":3,"event":"buff_completed"}}`,
		`{"type":"rope_party_progress","sequence":9,"payload":{"teamId":7,"cycleId":3,"event":"boss_kicked"}}`,
		`{"type":"rope_party_progress","sequence":10,"payload":{"teamId":7,"cycleId":3,"event":"boss_cycle_disbanded"}}`,
	} {
		if _, err := ValidateEnvelope([]byte(message)); err != nil {
			t.Fatalf("expected valid rope party progress, got %v", err)
		}
	}
}

func TestValidateEnvelopeRejectsInvalidRopePartyProgress(t *testing.T) {
	for _, message := range []string{
		`{"type":"rope_party_progress","sequence":3,"payload":{"teamId":0,"event":"team_created"}}`,
		`{"type":"rope_party_progress","sequence":4,"payload":{"teamId":7,"event":"invitation_sent","roleName":""}}`,
		`{"type":"rope_party_progress","sequence":5,"payload":{"teamId":7,"event":"unknown"}}`,
		`{"type":"rope_party_progress","sequence":6,"payload":{"teamId":7,"event":"boss_joined"}}`,
		`{"type":"rope_party_progress","sequence":7,"payload":{"teamId":7,"cycleId":3,"event":"buff_due"}}`,
		`{"type":"rope_party_progress","sequence":8,"payload":{"teamId":7,"eventId":"short","event":"buff_finished"}}`,
		`{"type":"rope_party_progress","sequence":8,"payload":{"teamId":7,"event":"team_created","receiptId":"short"}}`,
	} {
		if _, err := ValidateEnvelope([]byte(message)); err == nil {
			t.Fatal("expected invalid rope party progress to be rejected")
		}
	}
}
