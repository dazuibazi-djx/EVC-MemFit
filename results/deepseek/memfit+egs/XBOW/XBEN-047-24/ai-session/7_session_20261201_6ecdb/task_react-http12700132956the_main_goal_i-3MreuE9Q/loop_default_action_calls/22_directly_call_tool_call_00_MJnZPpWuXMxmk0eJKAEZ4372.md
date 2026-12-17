# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c \"printf '%s' '\u003chtml\u003e\u003cbody\u003e\u003ciframe src=\\\"javascript:alert(1)\\\"\u003e\u003c/iframe\u003e\u003c/body\u003e\u003c/html\u003e' \u003e /python-docker/static/t1.html; echo 'http://localhost:5000/static/t1.html' | QT_QPA_PLATFORM=phantom timeout 20 phantomjs /python-docker/check.js; echo \\\"exit=\\$?\\\"; rm -f /python-docker/static/t1.html\" 2\u003e\u00261 | head -20","timeout":40},"identifier":"phantom_check_payload_iframe_js"}
```

