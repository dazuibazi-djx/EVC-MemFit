# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提交 script 标签 payload 检查是否原样反射","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"headers":{"Content-Type":"application/x-www-form-urlencoded"},"keyword":"alert('XSS')","method":"POST","timeout":10,"url":"http://127.0.0.1:32978/page"},"identifier":"xss_script_payload"}
```

