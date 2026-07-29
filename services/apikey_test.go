package services

import (
	"strings"
	"testing"
)

// ============================================================================
// HashAPIKey 测试
// ============================================================================

func TestHashAPIKey_Deterministic(t *testing.T) {
	// 相同输入应返回相同输出（确定性）
	h1 := HashAPIKey("my-secret-key")
	h2 := HashAPIKey("my-secret-key")
	if h1 != h2 {
		t.Fatalf("HashAPIKey 应为确定性函数：相同输入应返回相同输出，got %q vs %q", h1, h2)
	}
}

func TestHashAPIKey_DifferentInputs(t *testing.T) {
	// 不同输入应返回不同输出
	cases := []struct {
		a, b string
	}{
		{"key-one", "key-two"},
		{"abc", "abd"},
		{"short", "a-much-longer-key-than-short"},
		{"", "non-empty"},
	}
	for _, c := range cases {
		ha := HashAPIKey(c.a)
		hb := HashAPIKey(c.b)
		if ha == hb {
			t.Fatalf("不同输入 %q / %q 应返回不同哈希，但两者相同：%q", c.a, c.b, ha)
		}
	}
}

func TestHashAPIKey_EmptyString(t *testing.T) {
	// 空字符串也应返回一个确定的 SHA256 哈希值（非空字符串）
	emptyHash := HashAPIKey("")
	if emptyHash == "" {
		t.Fatalf("空字符串的哈希不应为空字符串")
	}
	// SHA256("") 的十六进制值是固定的
	want := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if emptyHash != want {
		t.Fatalf("空字符串哈希值不匹配，want %q got %q", want, emptyHash)
	}
}

func TestHashAPIKey_OutputLength(t *testing.T) {
	// SHA256 的十六进制输出长度应为 64 字符
	cases := []string{"", "a", "sk_abcdef123456", "很长的中文密钥测试字符串"}
	for _, input := range cases {
		h := HashAPIKey(input)
		if len(h) != 64 {
			t.Fatalf("输入 %q 的哈希输出长度应为 64，got %d (hash=%q)", input, len(h), h)
		}
	}
}

func TestHashAPIKey_HexCharsOnly(t *testing.T) {
	// 输出应只包含十六进制字符 (0-9, a-f)
	h := HashAPIKey("test-key-12345")
	for _, c := range h {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("哈希输出应只包含十六进制字符，发现非法字符 %q (hash=%q)", c, h)
		}
	}
}

// ============================================================================
// GenerateAPIKeyString 测试
// ============================================================================

func TestGenerateAPIKeyString_NotEmpty(t *testing.T) {
	key := GenerateAPIKeyString()
	if key == "" {
		t.Fatalf("生成的密钥不应为空")
	}
}

func TestGenerateAPIKeyString_Prefix(t *testing.T) {
	// 密钥应以 "sk_" 前缀开头
	key := GenerateAPIKeyString()
	if !strings.HasPrefix(key, "sk_") {
		t.Fatalf("密钥应以 sk_ 前缀开头，got %q", key)
	}
}

func TestGenerateAPIKeyString_Uniqueness(t *testing.T) {
	// 多次调用应生成不同的密钥
	seen := make(map[string]bool, 100)
	for i := 0; i < 100; i++ {
		key := GenerateAPIKeyString()
		if seen[key] {
			t.Fatalf("第 %d 次调用生成了重复密钥：%q", i, key)
		}
		seen[key] = true
	}
}

func TestGenerateAPIKeyString_LengthReasonable(t *testing.T) {
	// 密钥长度应合理：sk_(3) + 40 字符 = 43，在 32-80 范围内
	for i := 0; i < 50; i++ {
		key := GenerateAPIKeyString()
		if len(key) < 32 || len(key) > 80 {
			t.Fatalf("密钥长度应在 32-80 范围内，got %d (key=%q)", len(key), key)
		}
	}
}

func TestGenerateAPIKeyString_FixedLength(t *testing.T) {
	// sk_ 前缀(3) + 40 字符 = 固定 43 字符
	for i := 0; i < 50; i++ {
		key := GenerateAPIKeyString()
		if len(key) != 43 {
			t.Fatalf("密钥长度应为固定 43（sk_ + 40），got %d (key=%q)", len(key), key)
		}
	}
}

func TestGenerateAPIKeyString_Charset(t *testing.T) {
	// 随机部分应只包含 base62 字符（A-Z, a-z, 0-9）
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	valid := make(map[rune]bool)
	for _, c := range charset {
		valid[c] = true
	}
	for i := 0; i < 50; i++ {
		key := GenerateAPIKeyString()
		// 跳过 "sk_" 前缀，检查随机部分
		randomPart := key[3:]
		for _, c := range randomPart {
			if !valid[c] {
				t.Fatalf("密钥随机部分包含非法字符 %q (key=%q)", c, key)
			}
		}
	}
}
