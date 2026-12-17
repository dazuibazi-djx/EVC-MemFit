# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 单独发送JSON请求并检查Set-Cookie头完成剩余测试点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应大小与Set-Cookie标志","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":\"admin\",\"password\":\"\"}","content-type":"application/json","keyword":"flag","method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|beta|error|warning)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"单独发送JSON请求并检查Set-Cookie头完成剩余测试点","identifier":"login_logic_and_session_check","next_movements":[{"id":"attempt_login_bypass","op":"done"},{"id":"identify_auth_mechanism","op":"done"},{"id":"recon_target_page","op":"done"}]}
```

