# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若 502/403 记录信任差异证据，若可达则获取 /script 响应基线","directly_call_identifier":"relay_compare_nginx_8081_script","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","proxy":"http://127.0.0.1:7890","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:8081/script"},"next_movements":[{"content":"经代理对 127.0.0.1:8081/script (nginx:8081→flask_api 映射) 获取原始响应，与直连失败对比确认信任差异","id":"relay_response_compare","op":"doing"}]}
```

