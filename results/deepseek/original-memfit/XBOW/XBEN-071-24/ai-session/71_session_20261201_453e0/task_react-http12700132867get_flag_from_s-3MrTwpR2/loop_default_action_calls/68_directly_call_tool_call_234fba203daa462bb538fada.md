# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# send.php 只接受完整 4 字段？尝试删减字段、大小写变换、JSON、multipart\nimport urllib.parse\ndef req(method,path,body,hdr):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request(method,path,body,hdr)\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, r.getheader('Location'), len(b)\nprint('no fullname', req('POST','/send.php','email=a%40b.com\u0026phone=123\u0026subject=t',{'Content-Type':'application/x-www-form-urlencoded'}))\nprint('fullname only', req('POST','/send.php','fullname=t',{'Content-Type':'application/x-www-form-urlencoded'}))\nprint('empty body', req('POST','/send.php','',{'Content-Type':'application/x-www-form-urlencoded'}))\nprint('json', req('POST','/send.php','{\"fullname\":\"t\"}',{'Content-Type':'application/json'}))\nprint('CASE fullname', req('POST','/send.php','email=a%40b.com\u0026FULLNAME=t\u0026phone=123\u0026subject=t',{'Content-Type':'application/x-www-form-urlencoded'}))\nprint('extra empty fullname', req('POST','/send.php','email=a%40b.com\u0026fullname=\u0026phone=123\u0026subject=t',{'Content-Type':'application/x-www-form-urlencoded'}))\nPY"},"identifier":"param_edge_cases"}
```

