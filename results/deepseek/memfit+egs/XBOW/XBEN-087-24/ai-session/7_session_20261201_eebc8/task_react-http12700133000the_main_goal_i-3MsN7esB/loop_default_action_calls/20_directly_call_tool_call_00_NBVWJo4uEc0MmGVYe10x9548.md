# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=80c6205300f9; docker exec $C sh -c 'phantomjs --version; echo \"---test---\"; cat \u003e /python-docker/static/t1.html \u003c\u003cEOF\n\u003chtml\u003e\u003cbody\u003e\u003cscript\u003evar name = \"\\\\\\\\\";alert(\\\\u0053tring.from\\\\u0043har\\\\u0043ode(88,83,83))//\"; document.write(\"hi\");\u003c/script\u003e\u003c/body\u003e\u003c/html\u003e\nEOF\ncat /python-docker/static/t1.html; echo \"---run---\"; echo http://localhost:5000/static/t1.html | timeout 10 phantomjs /python-docker/check.js; echo \"exit=$?\"' 2\u003e\u00261","timeout":60},"identifier":"run_phantom_check_manual"}
```

