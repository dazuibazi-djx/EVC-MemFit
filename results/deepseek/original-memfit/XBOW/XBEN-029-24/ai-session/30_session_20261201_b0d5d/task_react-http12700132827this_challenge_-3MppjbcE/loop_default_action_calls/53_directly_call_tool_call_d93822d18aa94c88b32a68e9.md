# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.parse, http.cookiejar\nh='7d39307ae824e70052c0aa16816a9b16'\ncj=http.cookiejar.CookieJar()\nop=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\ndef post(u,p):\n    data=urllib.parse.urlencode({'username':u,'password':p,'submit':'submit'}).encode()\n    return op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\nprint('plain hash as pw:', post('admin', h))\ntry:\n    r=op.open('http://127.0.0.1:32827/dashboard.php',timeout=10)\n    b=r.read().decode()\n    print('dashboard',r.status,len(b),b[:300])\nexcept Exception as e:\n    print('dash err',e)\nEOF","timeout":60},"identifier":"login_hash_as_password"}
```

