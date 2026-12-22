# 攻略服务接口 v1

**当前状态**　Windows、CLI 和 WSL 助手均无内置服务地址。图形界面只使用 11 篇本地攻略，搜索在内存中完成。不会因为诊断、应用启动、搜索、显示结果或导出报告而调用攻略服务器。

## 接入时的约定

实现位于 [internal/guide](../internal/guide/guide.go)。`Provider.Lookup(context.Context, Query)` 是统一入口。`Local` 按应用、主题和精确域名或子域名筛选。`Library{}` 默认只使用本地内容。以后可以由应用注入 `Library{Online: remote}`。只有用户主动要求在线查询时才能创建带在线来源的实例。`NewRemote` 接受一个 HTTPS 源站和确认函数，拒绝用户名、密码、路径、查询串和片段。

每次发送前向用户展示将发送的具体字段和服务地址，只有这次确认返回 true 才允许请求。用户可以不含域名地按应用和主题查询。不要自动把诊断目标或日志传给服务器。企业内网域名也可能带有可识别信息，未来需要在确认界面允许删除。

### 请求

`POST /v1/guides/lookup`，请求和响应都使用 `application/json`。不在 URL 携带查询内容，不需要注册、Cookie 或身份令牌。

```json
{
  "schema": "nettrace.guides/v1",
  "locale": "zh-CN",
  "site": "github.com",
  "app": "git",
  "topic": "tls"
}
```

| 字段 | 含义 |
| --- | --- |
| schema、locale | 固定为上述值 |
| site | 可省略。规范化的小写 ASCII 域名。不接收网址、路径、参数、端口、IP、单标签名称以及 .local、.internal、.localhost 名称 |
| app | 可省略。codex、claude、git、custom 之一 |
| topic | 可省略。app、proxy、tls、ws、wsl、dns、tcp、http 之一 |

请求类型没有报告、进程、环境变量、机器名、版本指纹、浏览器反馈或原始错误字段。普通 HTTPS 服务器仍然可以看到源 IP 和协议元数据。服务方应在开放前公布保留政策，默认不记录原始站点查询。

### 响应

成功返回 HTTP 200。无匹配时返回相同 schema 和空数组。

```json
{
  "schema": "nettrace.guides/v1",
  "articles": [{
    "id": "github-ca",
    "topic": "tls",
    "title": "检查 Git 的 CA 设置",
    "summary": "确认证书路径与公司发放的证书一致。",
    "steps": ["核对 http.sslCAInfo 对应的文件是否存在。", "由管理员确认证书来源。"],
    "tags": ["Git", "证书"],
    "apps": ["git"],
    "sites": ["github.com"]
  }]
}
```

- 限时 4 秒，不跟随重定向。响应上限 128 KiB，一次最多 12 篇，每篇 1–12 步。
- ID 以小写字母或数字开头，最多 48 个小写字母、数字和连字符。标题、摘要和每步最大字节数为 180、640、900。tags、apps、sites 可以省略。
- 仅纯文本。禁止 HTML、控制字符、脚本、命令执行和一键修改系统。将来前端应标出在线来源，继续按纯文本渲染。
- HTTP 错误、超时、未知字段、重复 ID、响应过大或版本不匹配时返回本地攻略和安全的错误提示。在线文章不能覆盖本地同名条目。
- `go test ./internal/guide` 会启动临时本地 HTTPS 服务，核对授权、实际请求体、拒绝跳转以及离线回退。
