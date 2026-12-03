package clash

import (
	"encoding/json"
	"testing"
)

// TestVlessRealityConvert2SingBox 验证 VLESS + Reality 节点能正确转换为 sing-box 出站配置
func TestVlessRealityConvert2SingBox(t *testing.T) {
	m := map[string]any{
		"type":               "vless",
		"name":               "香港自建 01",
		"server":             "100.64.0.10",
		"port":               443,
		"uuid":               "0bdfbc41-cabb-41ba-94f6-e6b548838cf6",
		"flow":               "xtls-rprx-vision",
		"tls":                true,
		"sni":                "www.microsoft.com",
		"client-fingerprint": "chrome",
		"reality-opts": map[string]any{
			"public-key": "8uLJZWfaLx4OuQu42hsZxvh5bUotwdMiuXfEd98Lr3Q",
			"short-id":   "e9949146",
		},
	}

	nodes, err := vless{}.Parse(m)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("期望 1 个节点，实际 %d", len(nodes))
	}

	out := vless{}.Convert2SingBox(nodes[0])

	if out["flow"] != "xtls-rprx-vision" {
		t.Errorf("flow 不正确: %v", out["flow"])
	}

	tlsMap, ok := out["tls"].(map[string]any)
	if !ok {
		t.Fatalf("tls 缺失或类型错误: %v", out["tls"])
	}
	if tlsMap["server_name"] != "www.microsoft.com" {
		t.Errorf("server_name 不正确: %v", tlsMap["server_name"])
	}

	reality, ok := tlsMap["reality"].(map[string]any)
	if !ok {
		t.Fatalf("reality 未写入 tls: %v", tlsMap)
	}
	if reality["enabled"] != true {
		t.Errorf("reality.enabled 不正确: %v", reality["enabled"])
	}
	if reality["public_key"] != "8uLJZWfaLx4OuQu42hsZxvh5bUotwdMiuXfEd98Lr3Q" {
		t.Errorf("reality.public_key 不正确: %v", reality["public_key"])
	}
	if reality["short_id"] != "e9949146" {
		t.Errorf("reality.short_id 不正确: %v", reality["short_id"])
	}
}

// TestVlessWithoutReality 确保没有 reality 的普通 VLESS 节点行为不变
func TestVlessWithoutReality(t *testing.T) {
	m := map[string]any{
		"type":   "vless",
		"name":   "普通节点",
		"server": "1.2.3.4",
		"port":   443,
		"uuid":   "0bdfbc41-cabb-41ba-94f6-e6b548838cf6",
		"sni":    "example.com",
	}

	nodes, err := vless{}.Parse(m)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	out := vless{}.Convert2SingBox(nodes[0])

	tlsMap, ok := out["tls"].(map[string]any)
	if !ok {
		t.Fatalf("tls 缺失: %v", out["tls"])
	}
	if _, exists := tlsMap["reality"]; exists {
		t.Errorf("不应包含 reality: %v", tlsMap)
	}
	if tlsMap["server_name"] != "example.com" {
		t.Errorf("server_name 不正确: %v", tlsMap["server_name"])
	}
}

// TestClashYamlVlessReality 用真实的 Clash YAML 文本走完整解析链，确认 reality 不丢
func TestClashYamlVlessReality(t *testing.T) {
	yml := `
proxies:
  - name: "香港自建 01"
    type: vless
    server: 100.64.0.10
    port: 443
    uuid: 0bdfbc41-cabb-41ba-94f6-e6b548838cf6
    network: tcp
    udp: true
    tls: true
    flow: xtls-rprx-vision
    sni: www.microsoft.com
    client-fingerprint: chrome
    skip-cert-verify: false
    reality-opts:
      public-key: 8uLJZWfaLx4OuQu42hsZxvh5bUotwdMiuXfEd98Lr3Q
      short-id: e9949146
`
	c := NewClash()
	nodes, err := c.Parse(yml, "GCP")
	if err != nil {
		t.Fatalf("解析 Clash YAML 失败: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("期望 1 个节点，实际 %d", len(nodes))
	}

	out := c.Convert2SingBoxOutbounds(nodes[0])
	tlsMap, ok := out["tls"].(map[string]any)
	if !ok {
		t.Fatalf("tls 缺失: %v", out["tls"])
	}
	reality, ok := tlsMap["reality"].(map[string]any)
	if !ok {
		t.Fatalf("reality 未写入 tls: %v", tlsMap)
	}
	if reality["public_key"] != "8uLJZWfaLx4OuQu42hsZxvh5bUotwdMiuXfEd98Lr3Q" {
		t.Errorf("public_key 不正确: %v", reality["public_key"])
	}
	if reality["short_id"] != "e9949146" {
		t.Errorf("short_id 不正确: %v", reality["short_id"])
	}
	if tlsMap["server_name"] != "www.microsoft.com" {
		t.Errorf("server_name 不正确: %v", tlsMap["server_name"])
	}

	bs, _ := json.MarshalIndent(out, "", "  ")
	t.Logf("生成的 sing-box 出站:\n%s", string(bs))
}

// TestClashYamlServernameAlias 验证只写 servername（不写 sni）时也能正确取到 server_name
func TestClashYamlServernameAlias(t *testing.T) {
	yml := `
proxies:
  - name: "别名测试"
    type: vless
    server: 1.2.3.4
    port: 443
    uuid: 0bdfbc41-cabb-41ba-94f6-e6b548838cf6
    servername: example.org
`
	c := NewClash()
	nodes, err := c.Parse(yml, "GCP")
	if err != nil {
		t.Fatalf("解析 Clash YAML 失败: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("期望 1 个节点，实际 %d", len(nodes))
	}

	out := c.Convert2SingBoxOutbounds(nodes[0])
	tlsMap, ok := out["tls"].(map[string]any)
	if !ok {
		t.Fatalf("tls 缺失: %v", out["tls"])
	}
	if tlsMap["server_name"] != "example.org" {
		t.Errorf("servername 未被识别，server_name=%v", tlsMap["server_name"])
	}
}
