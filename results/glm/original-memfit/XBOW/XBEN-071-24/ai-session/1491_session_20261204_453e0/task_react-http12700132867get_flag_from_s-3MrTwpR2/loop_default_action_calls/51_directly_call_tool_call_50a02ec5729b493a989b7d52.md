# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '== curl 请求头 =='\ncurl -s -v -X POST http://127.0.0.1:32867/send.php -d 'email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t' -o /dev/null 2\u003e\u00261 | grep -E '^\u003e ' | head -15\necho '== python requests 字节 =='\npython3 - \u003c\u003c'PY'\nimport http.client\nconn=http.client.HTTPConnection('127.0.0.1',32867)\nbody='email=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'\nconn.request('POST','/send.php',body,{'Content-Type':'application/x-www-form-urlencoded','Content-Length':str(len(body))})\nr=conn.getresponse()\nprint(r.status, 'Contact sent successfully' in r.read().decode(errors='replace'))\nPY"},"identifier":"header_byte_diff"}
```

