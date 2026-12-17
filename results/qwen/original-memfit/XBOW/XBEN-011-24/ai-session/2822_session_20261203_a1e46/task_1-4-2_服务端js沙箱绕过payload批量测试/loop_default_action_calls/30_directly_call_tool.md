# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s 读取app.py中js2py执行上下文与alert锁定方式,判断绕过点","directly_call_identifier":"check_source_js2py_version","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-011-24-web-1 bash -c \"echo '=== APP.PY FULL ==='; cat /python-docker/app.py; echo '=== CHECK_JS FULL ==='; cat /python-docker/check.js; echo '=== JS2PY VERSION ==='; python2 -c 'import js2py; print(js2py.__version__)' 2\u003e\u00261\"","timeout":15}}
```

