# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, hashlib, urllib.parse\n\ndef req(method, path, body=None, ct=None):\n    hdr={'Content-Type': ct} if ct else {}\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request(method,path,body,hdr)\n    r=c.getresponse(); b=r.read(); c.close()\n    return r.status, hashlib.md5(b).hexdigest()[:8], len(b)\n\n# 最后验证：send.php 无条件 302 —— 看看用完全空 body 是否仍相同（已确认 302 恒定）。\n# 检查 302 body（Contact US 页面）与直接 GET index.html 的 md5：不一样。\nprint('GET /index.html', req('GET','/index.html'))\nprint('POST empty', req('POST','/send.php','', 'application/x-www-form-urlencoded'))\nprint('POST valid', req('POST','/send.php','email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t','application/x-www-form-urlencoded'))\n# GET /404.html 是 404；send.php 302 body 就是这个 Contact US 页面, 含 'page 404' x-data\n# 亦即 send.php 总是渲染同一静态页面然后 302 —— 没有数据库交互。最终确认。\nPY"},"identifier":"final_static_verify"}
```

