# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 修正认知：urllib 的 False 是跟随 302 到 index.html 的结果，302 本体永远是 sent-successfully。send.php 无响应差异。\n# 尝试 GET 参数是否被渲染进响应体\ndef get(q):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('GET','/send.php'+q)\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, r.getheader('Location'), 'SENTOK' if 'Contact sent successfully' in b else 'sent-no', 'WELCOME' if 'Welcome!' in b else 'w-no', 'CONTACTUS' if 'Contact US' in b else 'cu-no', len(b)\nprint('plain', get(''))\nfor q in ['?fullname=MARKERX','?email=MARKERX','?subject=MARKERX','?phone=MARKERX','?msg=MARKERX','?id=1']:\n    print(q, get(q))\nPY"},"identifier":"get_param_render_test"}
```

