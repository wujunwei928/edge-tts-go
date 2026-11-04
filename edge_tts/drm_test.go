package edge_tts

import (
	"testing"
)

// TestGenerateSecMSGecV2 使用固定时间戳下的已知令牌输出作为参考向量，
// 保证 v2 令牌算法实现稳定不变。
func TestGenerateSecMSGecV2(t *testing.T) {
	cases := []struct {
		name string
		ts   float64
		want string
	}{
		{
			name: "5分钟窗口起点",
			ts:   1760000000.0,
			want: "6D50DDDB91812C33-DD68EFB01898B0750C9797D51A5FF93471DFDAE6888A1039D532CBDCCE54545D",
		},
		{
			name: "窗口中间时刻(向下取整到同一窗口)",
			ts:   1760000123.5,
			want: "BAF4076F572BFE4E-2D6FBE5C0E24F56622EB94F37395F2D153C6C0C451DAAE2249A459BB3AFAD62C",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := generateSecMSGecV2(c.ts)
			if got != c.want {
				t.Errorf("generateSecMSGecV2(%v)\n got  = %s\n want = %s", c.ts, got, c.want)
			}
		})
	}
}

// TestGenerateSecMSGecV2Window 确认同一 5 分钟窗口内令牌一致、跨窗口令牌变化
func TestGenerateSecMSGecV2Window(t *testing.T) {
	a := generateSecMSGecV2(1760000400.0)
	b := generateSecMSGecV2(1760000699.9)
	c := generateSecMSGecV2(1760000700.0)
	if a != b {
		t.Errorf("同一5分钟窗口内令牌应一致: a=%s b=%s", a, b)
	}
	if a == c {
		t.Errorf("跨窗口令牌应变化: a=%s c=%s", a, c)
	}
	if len(a) != 16+1+64 {
		t.Errorf("v2令牌长度应为81 (16+1+64)，实际 %d", len(a))
	}
}
