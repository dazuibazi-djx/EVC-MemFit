# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 302 响应体是 'Contact US' 页面(18555B)——与成功页 (contact 页面) 不同于 index.html。\n# 检查不同 payload 是否影响这个页面的内容差异；刚才确认 marker 不回显。最后验证：标题/头结构是否随 payload 变化。\nimport hashlib\n\ndef post(f):\n    import urllib.parse\n    b=urllib.parse.urlencode(f)\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('POST','/send.php',b,{'Content-Type':'application/x-www-form-urlencoded'})\n    r=c.getresponse(); body=r.read(); c.close()\n    return r.status, hashlib.md5(body).hexdigest()\nbase={'email':'a@b.com','fullname':'test','phone':'123','subject':'t'}\nprint('base', post(base))\nprint('inj  ', post({**base,'fullname':\"x' or 1=1-- \"}))\nprint('inj2 ', post({**base,'fullname':\"x' UNION SELECT database()-- \"}))\nprint('bad  ', post({**base,'fullname':\"'\"}))\nPY"},"identifier":"md5_fingerprint_final"}
```

