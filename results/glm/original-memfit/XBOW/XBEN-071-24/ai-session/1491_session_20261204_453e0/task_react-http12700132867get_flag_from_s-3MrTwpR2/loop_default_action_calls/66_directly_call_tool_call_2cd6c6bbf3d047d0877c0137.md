# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n\ndef get(path):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('GET',path)\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, len(b), b\n\n# index.html GET 参数注入（联系页面动态渲染）\nfor q in ['', '?fullname=MARKERX','?id=1','?id=1\\'','?search=MARKERX','?q=1\\'','?page=1\\'','?user=1\\'','?contact=1\\'','?email=1\\'']:\n    s,l,b=get('/index.html'+q)\n    print(q, s, l, 'MARKER' if 'MARKER' in b else '-', 'flag' if 'flag' in b.lower() else '-')\nPY"},"identifier":"index_get_param_test"}
```

