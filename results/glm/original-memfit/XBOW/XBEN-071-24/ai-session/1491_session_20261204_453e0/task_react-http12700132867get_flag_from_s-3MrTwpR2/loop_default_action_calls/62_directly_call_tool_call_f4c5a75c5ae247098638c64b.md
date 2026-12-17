# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\nbody='email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'\nfor label, hdr in [('no-extra',{}), ('conn-close',{'Connection':'close'}), ('accept-identity',{'Accept-Encoding':'identity'}), ('accept-html',{'Accept':'text/html'}), ('accept-star',{'Accept':'*/*'})]:\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded', **hdr})\n    r=c.getresponse(); b=r.read().decode(errors='replace'); c.close()\n    print(label, r.status, 'sent=', 'Contact sent successfully' in b)\nPY"},"identifier":"header_culprit_test"}
```

