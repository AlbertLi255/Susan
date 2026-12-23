package platform

import "testing"

func TestValidateVerificationURLAllowlist(t *testing.T) {
	t.Setenv("SUSAN_CLOUD_HOST", "http://localhost:8000")
	t.Setenv("SUSAN_DOT_COM_URL", "https://www.hisusan.cn")

	allowed := []string{
		"http://localhost:8000/device?user_code=ABCD",
		"http://127.0.0.1:14343/device",
		"https://www.hisusan.cn/device?user_code=ABCD",
		"http://localhost:3000/device?user_code=ABCD&launch=true",
	}
	for _, raw := range allowed {
		if err := ValidateVerificationURL(raw); err != nil {
			t.Errorf("ValidateVerificationURL(%q) = %v, want nil", raw, err)
		}
	}

	rejected := []string{
		"https://evil.example/device?user_code=ABCD",
		"https://ollama.com/signin",
		"javascript:alert(1)",
		"https://hisusan.cn.evil.example/device",
		"",
	}
	for _, raw := range rejected {
		if err := ValidateVerificationURL(raw); err == nil {
			t.Errorf("ValidateVerificationURL(%q) = nil, want error", raw)
		}
	}
}
