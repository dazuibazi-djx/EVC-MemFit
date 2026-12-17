# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含Success及Set-Cookie","directly_call_identifier":"login_with_extracted_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=7d39307ae824e70052c0aa16816a9b16\u0026submit=submit","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"next_movements":[{"content":"使用提取凭证登录并验证会话有效性","id":"login_verify_session","op":"add"}]}
```

