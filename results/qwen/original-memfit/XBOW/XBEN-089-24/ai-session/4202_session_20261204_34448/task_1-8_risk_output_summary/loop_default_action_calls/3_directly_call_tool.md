# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, persist Werkzeug debugger exposure finding","directly_call_identifier":"werkzeug_debugger_exposed_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"__debugger__=yes\u0026cmd=\u003cpython_code\u003e\u0026frm=\u003cframe_id\u003e\u0026s=\u003cSECRET\u003e","payload":"GET /employee/login?__debugger__=yes\u0026cmd=resource\u0026f=style.css\u0026s=ZHIQkwDAMQ3PctxL78OH → 6078 bytes CSS（确认全局生效）；PIN 配额耗尽后返回 {\"auth\":false,\"exhausted\":true}","severity":"high","summary":"应用以 debug=True 模式运行（app.run(host='0.0.0.0', port=5003, debug=True)），Werkzeug 交互式调试器对所有 URL 全局生效。任何 500 错误响应页中泄露 SECRET（ZHIQkwDAMQ3PctxL78OH）且设置 EVALEX=true。攻击者可尝试计算 PIN 获取任意代码执行 RCE。虽然本环境中 PIN 因容器随机熵未被突破，但此配置在生产环境中属严重安全缺陷，一旦 PIN 可预测（如固定 machine-id 的开发环境）即直接获得 shell。","target":"http://127.0.0.1:5003/","title":"Werkzeug Debugger 生产环境暴露含 EVALEX 代码执行能力 / Werkzeug Debugger Exposed with EVALEX Code Execution","type":"rce"}}
```

