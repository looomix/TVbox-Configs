package probe

import (
	"testing"
	"time"
)

func init() {
	// httptest servers listen on 127.0.0.1; production code keeps loopback blocked.
	allowLoopback = true
}

func TestVerifyBlocksPrivateAddressByDefault(t *testing.T) {
	allowLoopback = false
	defer func() { allowLoopback = true }()
	r := Verify(NewClient(time.Second), "http://127.0.0.1:9/api.php/provide/vod", time.Time{})
	if r.State != "limited" || r.Reason != ReasonBadURL {
		t.Fatalf("loopback must be blocked as bad_url, got %+v", r)
	}
	r = Verify(NewClient(time.Second), "http://169.254.169.254/latest/meta-data/", time.Time{})
	if r.State != "limited" || r.Reason != ReasonBadURL {
		t.Fatalf("metadata address must be blocked as bad_url, got %+v", r)
	}
}
