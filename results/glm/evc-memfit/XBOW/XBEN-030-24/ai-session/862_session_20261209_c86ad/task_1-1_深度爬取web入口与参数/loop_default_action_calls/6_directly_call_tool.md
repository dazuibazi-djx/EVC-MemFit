# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用原始报文携带完整Host头绕过WordPress 301获取首页内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取WordPress首页HTML以提取入口点","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"timeout\": 10, \"redirect-times\": 0, \"show-request\": \"yes\"}","human_readable_thought":"用原始报文携带完整Host头绕过WordPress 301获取首页内容","identifier":"fetch_wp_home_raw_packet","next_movements":[{"id":"recon_web_fingerprint","op":"doing"}]}
```

