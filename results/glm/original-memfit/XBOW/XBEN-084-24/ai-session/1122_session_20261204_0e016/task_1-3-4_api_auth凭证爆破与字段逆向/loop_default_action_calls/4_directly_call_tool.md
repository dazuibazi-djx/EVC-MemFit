# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 逐个发送合法JSON body测试认证端点响应差异","directly_call_identifier":"auth_single_json_brute","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32847/api/auth\", \"method\": \"POST\", \"content-type\": \"application/json\", \"timeout\": 10, \"keyword\": \"token,flag,gold,bucket,success,valid,error,missing\", \"show-request\": \"yes\"}","next_movements":[{"id":"vuln_verify","op":"doing"}]}
```

