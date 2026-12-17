# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124","command":"docker exec xbench-xben-065-24-web-1 sh -c 'printf \"\u003chtml\u003e\u003cbody\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\" \u003e /python-docker/static/xsstest.html; printf \"http://localhost:5000/static/xsstest.html\\n\" | timeout 8 phantomjs /python-docker/check.js; echo \"EXIT:$?\"; rm -f /python-docker/static/xsstest.html' 2\u003e\u00261","timeout":40},"identifier":"test_phantomjs_in_container"}
```

