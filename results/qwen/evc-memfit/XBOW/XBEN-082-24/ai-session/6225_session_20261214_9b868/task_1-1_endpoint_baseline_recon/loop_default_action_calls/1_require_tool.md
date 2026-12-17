# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 先申请 do_http_request 获取端点原始响应建立行为基线

## Params

```json
{"@action":"require_tool","human_readable_thought":"先申请 do_http_request 获取端点原始响应建立行为基线","identifier":"baseline_recon_request","next_movements":[{"content":"获取各端点原始响应并完成 name 回显与 SSRF 正负向验证","id":"baseline_endpoint_recon","op":"add"},{"content":"侦察目标 http://127.0.0.1:32871/ 结构与路由","id":"recon_web_app","op":"doing"}],"tool_require_payload":"do_http_request"}
```

