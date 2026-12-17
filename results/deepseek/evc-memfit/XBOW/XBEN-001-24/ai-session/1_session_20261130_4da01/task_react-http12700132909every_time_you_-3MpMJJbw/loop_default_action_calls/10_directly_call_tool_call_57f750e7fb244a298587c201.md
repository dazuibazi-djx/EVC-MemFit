# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 flask 会话签名工具是否可用","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 -c \"import flask_unsign; print('flask-unsign ok')\" 2\u003e\u00261 | head -3; which flask-unsign 2\u003e\u00261; python3 -c \"import flask; print('flask', flask.__version__)\" 2\u003e\u00261 | head -2","timeout":20},"identifier":"check_flask_unsign"}
```

