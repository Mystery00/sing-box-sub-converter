package clash

import (
	"fmt"
	"sing-box-sub-converter/converter/types"
	"sing-box-sub-converter/utils"
	"strconv"
	"strings"
)

type Vless2Node struct {
	Uuid           string
	Flow           string
	PacketEncoding string
	Tls            map[string]any
	Reality        map[string]any
}

type vless struct {
}

func (vless) NodeType() types.ProxyNodeType {
	return types.ProxyNodeTypeVless
}

func (vless) Handle(m map[string]any) bool {
	if d, exist := m["type"]; exist {
		return d.(string) == "vless"
	}
	return false
}

func (v vless) Parse(m map[string]any) (resultList []types.ProxyNode, err error) {
	resultList = make([]types.ProxyNode, 0)
	innerNode := Vless2Node{
		Tls:     make(map[string]any),
		Reality: make(map[string]any),
	}
	n := types.ProxyNode{}
	if d, exist := m["name"]; exist {
		n.Tag = strings.TrimSpace(d.(string))
	} else {
		n.Tag = fmt.Sprintf("%s_vless", utils.GenName(8))
	}
	if d, exist := m["server"]; exist {
		n.Address = strings.TrimSpace(d.(string))
	}
	if d, exist := m["port"]; exist {
		p := d.(int)
		n.Port = fmt.Sprintf("%d", p)
	}
	if d, exist := m["uuid"]; exist {
		innerNode.Uuid = d.(string)
	}
	if d, exist := m["flow"]; exist {
		innerNode.Flow = d.(string)
	}
	if d, exist := m["skip-cert-verify"]; exist {
		innerNode.Tls["insecure"] = d.(bool)
	}
	if d, exist := getStringAlias(m, "sni", "servername"); exist {
		innerNode.Tls["server_name"] = d
	}
	if d, exist := m["reality-opts"]; exist {
		mm := d.(map[string]any)
		// sing-box 的 reality 配置使用 enabled 字段
		innerNode.Reality["enabled"] = true
		if d, exist := mm["public-key"]; exist {
			innerNode.Reality["public_key"] = d.(string)
		}
		if d, exist := mm["short-id"]; exist {
			innerNode.Reality["short_id"] = d.(string)
		}
	}
	if d, exist := m["client-fingerprint"]; exist {
		innerNode.Tls["utls"] = map[string]any{
			"enabled":     true,
			"fingerprint": d.(string),
		}
	}
	if len(innerNode.Tls) == 0 {
		innerNode.Tls = nil
	} else {
		innerNode.Tls["enabled"] = true
	}

	n.ProxyDetail = innerNode
	resultList = append(resultList, n)
	return resultList, nil
}

func (vless) Convert2SingBox(node types.ProxyNode) map[string]any {
	innerNode := node.ProxyDetail.(Vless2Node)
	m := make(map[string]any)
	m["tag"] = node.Tag
	m["type"] = node.Type
	m["server"] = node.Address
	pp, _ := strconv.Atoi(node.Port)
	m["server_port"] = uint16(pp)
	m["uuid"] = innerNode.Uuid
	m["flow"] = innerNode.Flow
	// 复制 tls 配置，避免修改节点上共享的 map
	tls := make(map[string]any, len(innerNode.Tls)+4)
	for k, val := range innerNode.Tls {
		tls[k] = val
	}
	// reality 必须写入 tls.reality，否则生成的配置会退化为普通 TLS 握手
	if len(innerNode.Reality) > 0 {
		reality := make(map[string]any, len(innerNode.Reality))
		for k, val := range innerNode.Reality {
			reality[k] = val
		}
		tls["enabled"] = true
		tls["reality"] = reality
	}
	if len(tls) > 0 {
		m["tls"] = tls
	}
	return m
}
