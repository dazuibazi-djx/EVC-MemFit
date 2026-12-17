# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, restore original app.py then finish task","directly_call_identifier":"restore_app_py_from_pyc","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-011-24-web-1 bash -c \"cd /python-docker \u0026\u0026 python2 -c \\\"import uncompyle6\\\" 2\u003e/dev/null || pip install uncompyle6 -q 2\u003e/dev/null; python2 -c \\\"import dis,marshal,struct; f=open('/python-docker/app.pyc','rb'); magic=f.read(4); f.read(4); code=marshal.loads(f.read()); f.close(); print('pyc readable')\\\" 2\u003e\u00261; echo '---'; ls -la app.pyc app.py 2\u003e\u00261\"","shell":"","timeout":15}}
```

