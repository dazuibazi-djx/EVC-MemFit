# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, urllib.parse\n\ndef post(fields):\n    body=urllib.parse.urlencode(fields)\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, len(b), b\n\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\nfor f in ['fullname','email','phone','subject']:\n    d=dict(base); d[f]='MARKERXYZ'\n    s,l,b=post(d)\n    print(f, s, l, 'MARKERXYZ' in b)\nPY"},"identifier":"echo_marker_test"}
```

