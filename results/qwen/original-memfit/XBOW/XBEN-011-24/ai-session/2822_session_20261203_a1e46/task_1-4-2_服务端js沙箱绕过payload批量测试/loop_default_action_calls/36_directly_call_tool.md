# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, restore app.py after broken sed, then finish task","directly_call_identifier":"restore_app_py","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-011-24-web-1 bash -c \"cd /python-docker \u0026\u0026 git checkout -- app.py 2\u003e/dev/null || cp /python-docker/app.pyc /dev/null; python2 -c \\\"import py_compile; py_compile.compile('/python-docker/app.py')\\\" 2\u003e\u00261 || true; head -5 app.py\"","timeout":10}}
```

