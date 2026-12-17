# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: simple_crawler未跟随301，改用do_http_request获取跳转后页面内容

## Params

```json
{"@action":"require_tool","human_readable_thought":"simple_crawler未跟随301，改用do_http_request获取跳转后页面内容","identifier":"request_do_http_follow_redirect","next_movements":[{"content":"侦察目标Web应用指纹、目录结构与接口","id":"recon_web_fingerprint","op":"doing"}],"tool_require_payload":"do_http_request"}
```

