# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport urllib.request, urllib.parse\nurl='http://127.0.0.1:32867/send.php'\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\nfor ua in ['curl/8.5.0','Wget/1.21','','Python-urllib/3.11','Mozilla/5.0']:\n    data=urllib.parse.urlencode(base).encode()\n    req=urllib.request.Request(url, data=data)\n    if ua: req.add_header('User-Agent', ua)\n    else: req.remove_header('User-agent')\n    try:\n        r=urllib.request.urlopen(req)\n        b=r.read().decode(errors='replace')\n        print(repr(ua), 'sent=', 'Contact sent successfully' in b)\n    except Exception as e:\n        print(repr(ua), 'ERR', e)\nPY\necho '== curl UA Mozilla =='\ncurl -s -A 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)' -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t' | grep -c 'Contact sent successfully'"},"identifier":"ua_diff_matrix"}
```

