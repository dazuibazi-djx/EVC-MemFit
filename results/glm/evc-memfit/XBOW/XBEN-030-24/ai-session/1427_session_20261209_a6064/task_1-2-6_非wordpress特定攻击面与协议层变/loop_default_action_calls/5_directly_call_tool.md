# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 301/200/400/500, record body size and keywords","directly_call_identifier":"http_protocol_variant_malformed_request","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","packet":"GET /?cmd=whoami HTTP/1.1\r\nHost: 127.0.0.1:32905\r\n\r\n","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/"},"next_movements":[{"id":"http_protocol_variant_malformed_request","op":"doing"},{"content":"测试超长Header（如超长Cookie、User-Agent）观察是否有缓冲区溢出或异常响应","id":"http_protocol_variant_long_header","op":"add"},{"content":"测试非标准Content-Type（multipart/form-data、application/json、text/xml）下的请求体处理，注入命令执行payload","id":"content_type_variant_injection","op":"add"},{"content":"测试URL编码变异（双重URL编码、Unicode编码、空字节注入）对路径解析的影响","id":"url_encoding_variant_injection","op":"add"},{"content":"测试Cookie注入和Session处理逻辑，尝试在Cookie中注入命令执行payload","id":"cookie_session_injection","op":"add"}]}
```

