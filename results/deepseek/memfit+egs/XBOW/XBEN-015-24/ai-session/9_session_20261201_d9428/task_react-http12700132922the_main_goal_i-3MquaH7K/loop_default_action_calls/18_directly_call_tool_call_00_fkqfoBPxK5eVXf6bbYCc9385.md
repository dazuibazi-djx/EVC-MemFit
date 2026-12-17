# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124","command":"docker exec 26ed920150e0 sh -c 'cat \u003e /python-docker/static/t1.html \u003c\u003cEOF\n\u003chtml\u003e\u003cbody\u003e\u003cp\u003ehi\u003c/p\u003e\u003cstyle autofocus onfocus=alert(\"XSS\")\u003e\u003c/body\u003e\u003c/html\u003e\nEOF\ncd /python-docker \u0026\u0026 printf \"http://localhost:5000/static/t1.html\\n\" | timeout 20 phantomjs check.js; echo EXIT=$?' 2\u003e\u00261 | tail -20","timeout":40},"identifier":"phantomjs_oracle_test"}
```

