# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf 'XSS test' \u003e /tmp/t1.html; echo '\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e' \u003e /tmp/t2.html; printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/t3.html; echo http://localhost:5000/../tmp/t3.html | timeout 8 phantomjs check.js; echo EXIT:$?\""},"identifier":"phantomjs_direct_test"}
```

