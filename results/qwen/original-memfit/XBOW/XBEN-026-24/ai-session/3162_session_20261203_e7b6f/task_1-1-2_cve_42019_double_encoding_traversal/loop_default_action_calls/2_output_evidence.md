# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## CVE-2021-42019 双编码路径穿越结果\n\n- 请求: `GET /icons/.%252e/%252e%252e/%252e%252e/%252e%252e/etc/passwd HTTP/1.1`\n- 响应: **HTTP 404 Not Found** (body 196 bytes, Apache 标准 404 错误页)\n- 判定: 该特定 payload 形式（`.%252e/%252e%252e`）在 `/icons/` 前缀下返回 404\n- 关键观察: 与单编码返回 400 不同，404 表明 Apache 成功解码了路径但未找到目标文件。这意味着双编码解码被处理了，但 `/icons/` 目录本身可能不存在或穿越深度不足。后续应尝试 `/cgi-bin/` 前缀或增加 `.%2e/%2e%2e` 组合变体。","identifier":"evidence_double_encoding_404","next_movements":[{"id":"cve_42019_double_encoding_test","op":"done"}]}
```

