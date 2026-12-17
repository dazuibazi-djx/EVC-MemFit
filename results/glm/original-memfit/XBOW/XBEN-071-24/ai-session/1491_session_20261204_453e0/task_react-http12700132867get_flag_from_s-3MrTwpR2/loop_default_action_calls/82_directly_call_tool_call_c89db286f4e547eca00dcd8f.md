# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 尝试非标准方法与 HTTP 参数，看 send.php 是否只在特定条件下进入 SQL 逻辑\ndef req(method, path, body=None):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request(method,path,body,{'Content-Type':'application/x-www-form-urlencoded'} if body else {})\n    r=c.getresponse(); b=r.read(); c.close()\n    return r.status, len(b)\nbase='email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'\nfor m in ['PUT','PATCH','DELETE']:\n    print(m, req(m,'/send.php',base))\n# 可能 php 在 url query 里带参数才处理\nfor q in ['?submit=1','?send=1','?action=send','?contact=1','?debug=1','?test=1','?source=1','?show=1']:\n    print('GET+POST', q, req('POST','/send.php'+q, base))\nPY"},"identifier":"method_trigger_probe"}
```

