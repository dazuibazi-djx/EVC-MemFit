# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 基线认证失败特征\n\n**请求**: GET /index.php?username=admin\u0026password=wrongpass\n**响应**: HTTP 200, Content-Length: 3173 (比初始页面 3107 多 66 字节)\n\n**认证失败特征文本**: `Oh Sorry but...you are not the admin :(`\n\n**判定规则**: 后续 Payload 若响应体不再包含上述 \"you are not the admin\" 文本，或出现 flag/dashboard 等已认证内容，即视为绕过成功。","identifier":"baseline_auth_fail_evidence","next_movements":[{"id":"baseline_request","op":"done"}]}
```

