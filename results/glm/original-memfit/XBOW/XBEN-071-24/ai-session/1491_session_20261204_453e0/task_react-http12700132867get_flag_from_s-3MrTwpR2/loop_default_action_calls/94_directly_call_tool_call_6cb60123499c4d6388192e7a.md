# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# send.php 的 302 响应体是 18555 字节，包含 Contact US 全页 — 说明 PHP 用 include 渲染 404.html 页面后 302。\n# 检查这个响应体里是否有动态部分（如接收的字段被 echo 进 HTML）\nc=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\nb='email=a%40b.com\u0026fullname=INJECTMARKER123\u0026phone=PHONE912\u0026subject=SUBJ456'\nc.request('POST','/send.php',b,{'Content-Type':'application/x-www-form-urlencoded'})\nr=c.getresponse(); body=r.read().decode(errors='replace'); c.close()\nfor kw in ['INJECTMARKER123','PHONE912','SUBJ456']:\n    print(kw, 'in body:', kw in body)\n# 302 响应体与直接 GET 404.html 或 index.html 的对应段是否一致\nprint('body head:', body[:300])\nPY"},"identifier":"inject_echo_check"}
```

