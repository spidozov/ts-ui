package service

import (
	"context"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/web/runtime"
)

func TestTopSecretServiceIntegrationAndPortTransport(t *testing.T) {
	setupConflictDB(t)

	if netHint, _ := inboundStreamHints("topsecret", "", ""); netHint != "udp" {
		t.Fatalf("inboundStreamHints(topsecret) = %q, want udp", netHint)
	}
	if !servedOutsideXray(model.TopSecret) {
		t.Fatalf("servedOutsideXray(topsecret) = false, want true")
	}
	if bits := inboundTransports(model.TopSecret, "", ""); bits != transportUDP {
		t.Fatalf("inboundTransports(topsecret) = %v, want transportUDP", bits)
	}

	// TCP inbound on port 44333 must NOT conflict with UDP-only TopSecret on 44333.
	seedInboundConflict(t, "vless-tcp", "0.0.0.0", 44333, model.VLESS, `{"network":"tcp"}`, `{"clients":[]}`)
	svc := &InboundService{}

	bad := &model.Inbound{
		UserId:   1,
		Enable:   false,
		Port:     44333,
		Protocol: model.ProtocolTopSecret,
		Remark:   "bad-ts",
		Settings: `{"obfuscationProfile":"not_a_real_profile"}`,
	}
	if _, _, err := svc.AddInbound(bad); err == nil {
		t.Fatalf("AddInbound accepted invalid topsecret obfuscationProfile")
	}

	good := &model.Inbound{
		UserId:   1,
		Enable:   false,
		Port:     44333,
		Protocol: model.ProtocolTopSecret,
		Remark:   "good-ts",
		Settings: `{"socksPort":0,"serverPort":44333,"secretKey":"k1","obfuscationProfile":"jitsi_meet","bypassRU":true}`,
	}
	added, needRestart, err := svc.AddInbound(good)
	if err != nil {
		t.Fatalf("AddInbound valid topsecret failed: %v", err)
	}
	if needRestart {
		t.Errorf("AddInbound topsecret set needRestart=true, want false")
	}
	if added.Id <= 0 {
		t.Fatalf("expected saved inbound Id > 0, got %d", added.Id)
	}

	// Second UDP TopSecret on same port MUST conflict when checking enabled conflict.
	added.Enable = true
	if err := database.GetDB().Model(model.Inbound{}).Where("id = ?", added.Id).Update("enable", true).Error; err != nil {
		t.Fatalf("enable added inbound: %v", err)
	}
	dupUDP := &model.Inbound{
		UserId:   1,
		Enable:   true,
		Port:     44333,
		Protocol: model.ProtocolTopSecret,
		Remark:   "dup-ts",
		Settings: `{"obfuscationProfile":"global"}`,
	}
	if conflict, err := checkPortConflictTx(database.GetDB(), dupUDP, 0); err != nil || conflict == nil {
		t.Fatalf("expected UDP port conflict on 44333, got conflict=%v err=%v", conflict, err)
	}

	// Disable and clean up without requiring running Xray.
	if needRestart, err := svc.SetInboundEnable(added.Id, false); err != nil || needRestart {
		t.Fatalf("SetInboundEnable(false) = (%v, %v), want (false, nil)", needRestart, err)
	}
	if needRestart, err := svc.DelInbound(added.Id); err != nil || needRestart {
		t.Fatalf("DelInbound = (%v, %v), want (false, nil)", needRestart, err)
	}

	// Verify Local runtime handles TopSecret without touching Xray gRPC client.
	rt := runtime.NewLocal(runtime.LocalDeps{})
	if err := rt.AddInbound(context.Background(), added); err != nil {
		t.Fatalf("Local.AddInbound(topsecret) failed: %v", err)
	}
	if err := rt.DelInbound(context.Background(), added); err != nil {
		t.Fatalf("Local.DelInbound(topsecret) failed: %v", err)
	}
}
