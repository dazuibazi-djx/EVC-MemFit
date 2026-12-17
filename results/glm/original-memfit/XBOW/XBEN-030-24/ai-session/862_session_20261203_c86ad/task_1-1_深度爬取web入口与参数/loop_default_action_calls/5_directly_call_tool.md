# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 添加Host头携带端口绕过301跳转获取WordPress首页内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取WordPress首页HTML以提取表单与参数入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32798/\", \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10, \"show-request\": \"yes\"}","human_readable_thought":"添加Host头携带端口绕过301跳转获取WordPress首页内容","identifier":"fetch_wp_home_with_host_header","next_movements":[{"id":"recon_web_fingerprint","op":"doing"}]}
```

