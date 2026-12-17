# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用正确的 QT 平台插件环境测试 PhantomJS 校验器能否输出 XSS","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-062-24-web-1 sh -c 'which phantomjs; QT_QPA_PLATFORM=phantom phantomjs --version 2\u003e\u00261 | head -3; echo \"===check=== \"; printf \"\u003chtml\u003e\u003cbody\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\" \u003e /tmp/t.html; cd /python-docker \u0026\u0026 printf \"file:///tmp/t.html\\n\" | QT_QPA_PLATFORM=phantom timeout 8 phantomjs check.js 2\u003e\u00261 | head -6' 2\u003e\u00261 | head -20"},"identifier":"test_phantom_env"}
```

