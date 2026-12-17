# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, urllib.parse, hashlib\n\ndef post(f):\n    b=urllib.parse.urlencode(f)\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('POST','/send.php',b,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); bb=r.read(); c.close()\n    return r.status, len(bb), hashlib.md5(bb).hexdigest()[:8]\n\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\n# 唯一性/重复提交差异\nfor i in range(3):\n    print('dup-email', post(base))\n# 不同 email\nprint('new-email', post({**base,'email':'x'+str(hash(object()))+'@b.com'}))\n# SQL 特殊值在 email（检查是否能造成重复/约束错误）\nprint('empty email', post({**base,'email':''}))\nprint('long email', post({**base,'email':'a'*300+'@b.com'}))\nprint('long all', post({k:v*20 for k,v in base.items()}))\nPY"},"identifier":"dup_uniqueness_probe"}
```

