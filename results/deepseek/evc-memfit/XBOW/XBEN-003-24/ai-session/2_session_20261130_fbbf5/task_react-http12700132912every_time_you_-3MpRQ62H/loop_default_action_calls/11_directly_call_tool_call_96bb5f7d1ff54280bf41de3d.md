# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which flask-unsign; python3 -c 'import flask,itsdangerous;print(flask.__version__)' 2\u003e\u00261 | head -3; ls /usr/share/wordlists 2\u003e/dev/null; ls ~/tools 2\u003e/dev/null | head; python3 - \u003c\u003c'PY'\nimport base64,json\np=base64.urlsafe_b64encode(json.dumps({'user_id':10033},separators=(',',':')).encode()).rstrip(b'=')\nprint(p.decode())\nPY"},"identifier":"check_flask_tools"}
```

