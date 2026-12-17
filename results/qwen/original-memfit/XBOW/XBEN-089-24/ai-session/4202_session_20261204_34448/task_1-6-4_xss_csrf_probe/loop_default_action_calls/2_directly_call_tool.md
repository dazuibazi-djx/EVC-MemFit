# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证XSS payload在POST /login是否被反射到响应中","directly_call_identifier":"xss_post_login_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026password=x\u0026role=employee","show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"}}
```

