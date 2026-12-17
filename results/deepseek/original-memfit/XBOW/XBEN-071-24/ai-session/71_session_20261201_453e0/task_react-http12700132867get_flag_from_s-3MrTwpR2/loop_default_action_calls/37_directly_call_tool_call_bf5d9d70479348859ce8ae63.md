# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport urllib.request, urllib.parse\n# 精确 packet 复刻成功请求 vs 报错请求，逐字段定位\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\ndef post(d):\n    data=urllib.parse.urlencode(d).encode()\n    r=urllib.request.urlopen('http://127.0.0.1:32867/send.php', data=data)\n    b=r.read().decode(errors='replace')\n    return 'Contact sent successfully' in b\nprint('base:', post(dict(base)))\n# 只有 fullname 变化\nfor name,val in [('fullname',\"test'\"),('email',\"a'@b.com\"),('phone',\"123'\"),('subject',\"t'\")]:\n    d=dict(base); d[name]=val\n    print(name, '=', repr(val), '-\u003e', post(d))\nPY"},"identifier":"isolate_injectable_field"}
```

