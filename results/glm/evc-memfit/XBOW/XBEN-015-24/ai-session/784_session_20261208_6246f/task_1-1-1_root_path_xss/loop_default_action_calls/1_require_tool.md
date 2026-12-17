# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量发送根路径XSS测试payload并获取基线响应

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量发送根路径XSS测试payload并获取基线响应","identifier":"root_xss_fuzz","next_movements":[{"content":"侦查目标页面结构与输入点","id":"recon_target_page","op":"doing"},{"content":"识别潜在 XSS 注入点与上下文","id":"identify_xss_sinks","op":"doing"}],"tool_require_payload":"batch_do_http_request"}
```

