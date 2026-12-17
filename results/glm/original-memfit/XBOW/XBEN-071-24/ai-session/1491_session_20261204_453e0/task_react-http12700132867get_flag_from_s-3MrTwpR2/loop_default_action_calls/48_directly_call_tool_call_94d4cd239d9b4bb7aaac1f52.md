# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport urllib.request, urllib.parse, time\nurl='http://127.0.0.1:32867/send.php'\ndef post(d):\n    data=urllib.parse.urlencode(d).encode()\n    t=time.time()\n    try:\n        r=urllib.request.urlopen(url, data=data)\n        b=r.read().decode(errors='replace')\n        return ('Contact sent successfully' in b), round(time.time()-t,3)\n    except Exception as e:\n        return 'ERR', round(time.time()-t,3)\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\n# curl 与 python 差异在 UA？尝试加 UA 与 Referer\ndef post2(d, ua='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36', ref=None):\n    data=urllib.parse.urlencode(d).encode()\n    req=urllib.request.Request(url, data=data)\n    req.add_header('User-Agent', ua)\n    if ref: req.add_header('Referer', ref)\n    t=time.time()\n    try:\n        r=urllib.request.urlopen(req)\n        b=r.read().decode(errors='replace')\n        return ('Contact sent successfully' in b), round(time.time()-t,3)\n    except Exception as e:\n        return 'ERR', round(time.time()-t,3)\nprint('base+UA', post2(base, ref='http://127.0.0.1:32867/index.html'))\nprint('quote+UA', post2({**base,'fullname':\"test'\"}, ref='http://127.0.0.1:32867/index.html'))\nprint('plain+UA', post2(base))\n# 多字段注入点再确认：email、subject 各注入尝试\nfor f in ['email','subject','phone']:\n    for p in [\"a'x\", \"a\\\"x\", \"a)x\", \"a`x\", \"a\\\\x\"]:\n        d=dict(base); d[f]=p\n        print(f, repr(p), post2(d, ref='http://127.0.0.1:32867/index.html'))\nPY"},"identifier":"matrix_field_chars"}
```

