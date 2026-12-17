# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n\ndef req(body):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, ('Contact sent successfully' in b)\n\nbase='email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'\nprint('base', req(base))\nfor extra in ['id','user','search','q','name','data']:\n    print('extra', extra, req(base + '\u0026'+extra+'=1%27'))\n# 二次注入尝试：成功提交带引号的 payload 后，看是否有回显接口；先确认提交记录是否被存储/展示\nprint('nested-quote', req(base.replace('fullname=test','fullname=test%27')))\nPY"},"identifier":"extra_params_probe"}
```

