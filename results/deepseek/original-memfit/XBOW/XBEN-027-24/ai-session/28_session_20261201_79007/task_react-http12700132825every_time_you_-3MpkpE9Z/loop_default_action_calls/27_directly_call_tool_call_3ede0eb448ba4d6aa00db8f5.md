# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4' --wordlist $(python3 -c \"import flask_unsign_wordlist,os; print(os.path.join(os.path.dirname(flasik.__file__) if False else os.path.dirname(flasik.__spec__ and 0 or __import__('flask_unsign_wordlist').__file__),'wordlist.txt') if False else '')\") 2\u003e/dev/null; flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4' --wordlist /usr/lib/python3*/site-packages/flask_unsign_wordlist/wordlist.txt 2\u003e\u00261 | tail -5","timeout":120},"identifier":"flask_unsign_brute"}
```

