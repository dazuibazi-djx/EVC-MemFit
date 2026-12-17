# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 flask-unsign 及其字典是否可用","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"which flask-unsign flask-unsign-wordlist 2\u003e\u00261; python3 -c \"import flask_unsign; print('module ok')\" 2\u003e\u00261; ls /usr/share/wordlists 2\u003e\u00261 | head -30; ls /usr/share/flask-unsign-wordlists 2\u003e\u00261 | head -20","timeout":20},"identifier":"check_flask_unsign"}
```

