# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"c=xbench-xben-010-24-web-1; docker exec $c sh -c 'which phantomjs; phantomjs --version 2\u003e\u00261 | head -3; echo ===; cd /python-docker \u0026\u0026 printf \"%s\" \"\u003chtml\u003e\u003cscript\u003ealert(\\\"XSS\\\")\u003c/script\u003e\u003c/html\u003e\" \u003e static/t1.html \u0026\u0026 echo http://localhost:5000/static/t1.html | timeout 8 phantomjs check.js; echo \"rc=$?\"' 2\u003e\u00261 | head -30"},"identifier":"test_phantomjs_in_container"}
```

