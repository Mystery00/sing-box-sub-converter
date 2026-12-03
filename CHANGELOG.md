## 0.1.2

### 修复

- **VLESS Reality 转换丢失 Reality 配置**：`reality-opts` 解析后未写入 sing-box 出站的 `tls.reality`，导致生成的配置退化为普通 TLS 握手、Reality 节点无法连接。现已补写 `tls.reality`，并把 `reality.security` 更正为 sing-box 使用的 `enabled` 字段。
- **`tls` 共享 map 污染**：`Convert2SingBox` 改为复制 `tls` 后再写入，避免多次转换时修改节点上共享的 map。

### 优化

- **兼容 `servername` 字段**：`sni` 读取增加 `servername` 别名（Clash.Meta 生态常见写法），覆盖 VLESS / Trojan / VMess / Hysteria2 / AnyTLS。

### 测试

- 新增 VLESS Reality（map 层转换、Clash YAML 全链路）与 `servername` 别名识别的单元测试。
## 0.1.1

### 新增

- 订阅配置支持 `providers.yaml` 和 `providers.yml`，可以用 `#` 为配置项添加注释。字段名与 `providers.json` 相同。
- 启动时按 `providers.json`、`providers.yaml`、`providers.yml` 的顺序选取文件。已有 JSON 配置可以直接使用。迁移到 YAML 时，请将旧 JSON 改名备份并重启服务。此后编辑选中的文件即可热重载。

### 修复

- 启动时配置读取或解析失败会返回错误。运行期间热重载失败会保留上一次成功加载的配置。
