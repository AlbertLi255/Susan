package model

import "testing"

func TestIsHisusanRegistryHost(t *testing.T) {
	wantTrue := []string{
		"registry.hisusan.cn",
		"Registry.HiSusan.CN",
		" registry.hisusan.cn ",
		"registry.hisusan.cn:443",
	}
	for _, host := range wantTrue {
		if !IsHisusanRegistryHost(host) {
			t.Errorf("IsHisusanRegistryHost(%q) = false, want true", host)
		}
	}

	wantFalse := []string{
		"",
		"registry.ollama.ai",
		"ollama.com",
		"www.hisusan.cn",
		"hisusan.cn",
		"registry.hisusan.cn.example.com",
	}
	for _, host := range wantFalse {
		if IsHisusanRegistryHost(host) {
			t.Errorf("IsHisusanRegistryHost(%q) = true, want false", host)
		}
	}
}
