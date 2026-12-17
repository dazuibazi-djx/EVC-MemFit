# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003econfirm(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/t4.html; printf '\u003chtml\u003e\u003cbody\u003e\u003cscript\u003eprompt(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /tmp/t5.html; echo http://localhost:5000/../tmp/t4.html | timeout 8 phantomjs check.js; echo ---; echo http://localhost:5000/../tmp/t5.html | timeout 8 phantomjs check.js\""},"identifier":"test_confirm_prompt"}
```

