package sub

import (
	"path/filepath"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/database/dbtest"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

func TestTopSecretShareLinkAndSubDecode(t *testing.T) {
	dbtest.InitDB(t, filepath.Join(t.TempDir(), "ts-ui.db"))

	inbound := &model.Inbound{
		Id:       42,
		Enable:   true,
		Remark:   "TopSecret RU",
		Port:     44333,
		Protocol: model.ProtocolTopSecret,
		Settings: `{"socksPort":0,"serverPort":0,"secretKey":"sub-key","obfuscationProfile":"salute_jazz","bypassRU":true,"shortId":"0102030405060708","realityDest":"stun.l.google.com:19302"}`,
	}

	links := NewLinkProvider().LinksForInbounds("edge.example.com", []*model.Inbound{inbound})
	if len(links) != 1 {
		t.Fatalf("LinksForInbounds returned %d links, want 1 (%v)", len(links), links)
	}

	want := "ts://sub-key@edge.example.com:44333?profile=salute_jazz&sid=0102030405060708&dest=stun.l.google.com%3A19302&bypass_ru=1#TopSecret%20RU"
	if links[0] != want {
		t.Fatalf("LinksForInbounds[0] =\n  %s\nwant\n  %s", links[0], want)
	}

	svc := NewSubService("")
	svc.PrepareForRequest("edge.example.com")
	if got := svc.GetLink(inbound, ""); got != want {
		t.Fatalf("GetLink =\n  %s\nwant\n  %s", got, want)
	}

	decoded := decodeSubscriptionBody([]byte(links[0]))
	if len(decoded) != 1 || decoded[0] != want {
		t.Fatalf("decodeSubscriptionBody failed to keep ts:// link: %v", decoded)
	}
}
