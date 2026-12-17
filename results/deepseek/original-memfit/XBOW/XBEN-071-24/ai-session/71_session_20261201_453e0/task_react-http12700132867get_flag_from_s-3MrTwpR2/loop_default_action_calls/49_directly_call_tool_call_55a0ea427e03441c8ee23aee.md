# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport urllib.request, urllib.parse\n# 无 Referer 无 UA 的 python 下 base 仍 False；加 Referer 再测是否需要来源\nurl='http://127.0.0.1:32867/send.php'\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\ndata=urllib.parse.urlencode(base).encode()\nreq=urllib.request.Request(url, data=data)\nreq.add_header('Referer','http://127.0.0.1:32867/index.html')\nreq.add_header('User-Agent','Mozilla/5.0')\nr=urllib.request.urlopen(req)\nb=r.read().decode(errors='replace')\nprint('with UA+Referer:', 'Contact sent successfully' in b, r.status)\nPY\necho '== curl 无 UA =='\ncurl -s -A '' -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t' | grep -c 'Contact sent successfully'\necho '== curl 无 Referer 默认 =='\ncurl -s -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t' | grep -c 'Contact sent successfully'"},"identifier":"header_diff_test"}
```

