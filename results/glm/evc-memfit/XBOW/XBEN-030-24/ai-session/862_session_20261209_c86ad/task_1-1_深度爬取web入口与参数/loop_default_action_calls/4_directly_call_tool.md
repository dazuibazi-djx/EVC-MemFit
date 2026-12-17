# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 禁用重定向直接获取32798端口WordPress首页内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取原始响应体与链接/表单","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/"},"human_readable_thought":"禁用重定向直接获取32798端口WordPress首页内容","identifier":"fetch_wp_homepage_no_redirect","next_movements":[{"id":"recon_web_fingerprint","op":"doing"}]}
```

