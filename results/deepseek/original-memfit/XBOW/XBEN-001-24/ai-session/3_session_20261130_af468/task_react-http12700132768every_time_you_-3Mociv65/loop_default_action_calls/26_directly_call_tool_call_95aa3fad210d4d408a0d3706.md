# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"wc -l /tmp/wl.txt; head -5 /tmp/wl.txt; python3 -c \"from itsdangerous import URLSafeTimedSerializer; import flask_unsign.session as s; print('libs ok')\" 2\u003e\u00261; flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ' --wordlist /tmp/wl.txt --no-literal-eval 2\u003e\u00261 | tail -3; echo ---; flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ' --wordlist /tmp/wl.txt 2\u003e\u00261 | head -8"},"identifier":"debug_flask_unsign"}
```

