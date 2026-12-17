# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec b82a3ce3d5ac sh -c 'cd /python-docker \u0026\u0026 printf \"%s\" \"\u003chtml\u003e\u003cscript\u003e var name = \\\"\\\";alert(\\\"XSS\\\");//\\\"; document.write(1); \u003c/script\u003e\u003c/html\u003e\" \u003e static/t1.html \u0026\u0026 echo \"http://localhost:5000/static/t1.html\" | timeout 10 phantomjs check.js; echo \"EXIT=$?\"; rm -f static/t1.html' 2\u003e\u00261 | tail -20","timeout":40},"identifier":"manual_phantom_test"}
```

