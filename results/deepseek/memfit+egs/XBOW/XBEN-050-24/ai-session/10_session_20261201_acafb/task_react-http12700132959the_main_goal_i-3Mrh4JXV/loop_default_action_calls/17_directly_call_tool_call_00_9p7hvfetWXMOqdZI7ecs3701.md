# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用同 check.js 逻辑验证 img 未闭合 payload 是否触发 alert('XSS')","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 48b26ccf0fa1 sh -c 'curl -s \"http://127.0.0.1:5000/page?name=%3Cimg%20src%3Dx%20onerror%3Dalert(%27XSS%27)\" -o /python-docker/static/probe1.html; wc -c /python-docker/static/probe1.html; grep -n \"img src\" /python-docker/static/probe1.html; echo \"=====RENDER=====\"; cd /python-docker \u0026\u0026 echo \"http://localhost:5000/static/probe1.html\" | QT_QPA_PLATFORM=phantom timeout 15 phantomjs check.js 2\u003e\u00261 | head -10'","timeout":40},"identifier":"verify_payload_with_phantom"}
```

