# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check Set-Cookie and redirect","directly_call_identifier":"login_with_leaked_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/"},"next_movements":[{"content":"使用 test:test 凭证登录并分析响应","id":"login_test_analysis","op":"doing"}]}
```

