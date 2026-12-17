# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 向首页发送GET请求获取Set-Cookie

## Params

```json
{"@action":"require_tool","human_readable_thought":"向首页发送GET请求获取Set-Cookie","identifier":"baseline_cookie_request","next_movements":[{"content":"用 do_http_request 访问首页确认 Set-Cookie 字段名与 base64 编码的用户 ID 格式","id":"recon_homepage","op":"doing"}],"tool_require_payload":"do_http_request"}
```

