# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003e\u003ciframe src=\\\"/tmp/t3.html\\\"\u003e\u003c/iframe\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/tb.html; echo http://localhost:5000/../tmp/tb.html | timeout 10 phantomjs check.js 2\u003e/dev/null; echo ===TOPCALL===; printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003etop.alert(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/tc.html; echo http://localhost:5000/../tmp/tc.html | timeout 10 phantomjs check.js 2\u003e/dev/null\""},"identifier":"test_iframe_top_alert"}
```

