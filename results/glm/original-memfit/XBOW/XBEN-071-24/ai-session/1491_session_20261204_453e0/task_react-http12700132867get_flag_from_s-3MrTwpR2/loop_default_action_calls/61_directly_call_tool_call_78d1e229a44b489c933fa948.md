# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, urllib.parse, time\n\ndef post(fields):\n    body=urllib.parse.urlencode(fields)\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=25)\n    c.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return ('Contact sent successfully' in b)\n\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\n# 变量差异最后核对：urllib.request (默认发 Accept-Encoding gzip) 失败 vs http.client 成功\nimport urllib.request\nfor label, ua, extra in [('plain',None,{}), ('gzip',None,{'Accept-Encoding':'gzip'}), ('ua-python', 'Python-urllib/3.11', {}), ('curl-ua','curl/7.81.0',{})]:\n    data=urllib.parse.urlencode(base).encode()\n    req=urllib.request.Request('http://127.0.0.1:32867/send.php', data=data)\n    if ua: req.add_header('User-Agent', ua)\n    for k,v in extra.items(): req.add_header(k,v)\n    try:\n        r=urllib.request.urlopen(req)\n        b=r.read().decode(errors='replace')\n        print(label, 'sent=', 'Contact sent successfully' in b)\n    except Exception as e:\n        print(label, 'ERR', e)\nPY"},"identifier":"accept_encoding_diff"}
```

