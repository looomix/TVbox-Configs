package model

import "testing"

func TestCleanDisplayName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"164mshttpscluntopfunjson 湿妹 采集", "湿妹"},
		{"101msapple 美少女资源已修复", "美少女资源"},
		{"1447msxn--6orr3pi6g9uu 麒麟影音", "麒麟影音"},
		{"67msvv 影视 星光4K直连", "星光4K直连"},
		{"213ms我的 暴风资源2", "暴风资源2"},
		{"988ms金鹰 高清2K", "高清2K"},
		{"影视 卧龙资源直连", "卧龙资源直连"},
		{"西瓜 1080P中", "西瓜"},
		{"小胡资源 API快", "小胡资源"},
		{"杏吧资源站黄", "杏吧资源站"},
		{"暴风 (tv2.910501.xyz 2)", "暴风 (tv2.910501.xyz)"},
		{"黄色仓库 - NSFW", "黄色仓库"},
		{"普通影视", "普通影视"},
	}
	for _, c := range cases {
		if got := CleanDisplayName(c.in, "https://x.example.com/api.php/provide/vod"); got != c.want {
			t.Errorf("CleanDisplayName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := CleanDisplayName("", "https://www.example.com:8443/api.php"); got != "example.com:8443" {
		t.Errorf("empty name fallback = %q", got)
	}
}

func TestHostLabel(t *testing.T) {
	if got := HostLabel("https://www.example.com:8443/api.php/provide/vod"); got != "example.com:8443" {
		t.Errorf("HostLabel = %q", got)
	}
	if got := HostLabel("http://154.219.117.232:9981/a"); got != "154.219.117.232:9981" {
		t.Errorf("HostLabel ip = %q", got)
	}
}
