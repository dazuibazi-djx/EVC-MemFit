# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"200 与 Flask 风格 HTML, 可能 Set-Cookie","identifier":"recon_login_page","params":{"headers":"User-Agent: Mozilla/5.0\r\nAccept: */*","method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/login"},"reason":"采集 /login 页面响应头与 Cookie, 识别后端框架","tool_name":"do_http_request"},{"expectations":"403/302/404 之一, 对比指纹","identifier":"recon_flag_path","params":{"headers":"User-Agent: Mozilla/5.0\r\nAccept: */*","method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33068/flag"},"reason":"探测 /flag 是否被前端拦截或需认证","tool_name":"do_http_request"}],"identifier":"recon_login_and_flag"}
```

