# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 python3 - \u003c\u003c'PY'\nimport urllib.parse\np = open('/tmp/payload4.txt').read()\nbody = 'name=' + urllib.parse.quote(p, safe='')\nreq = 'POST /page HTTP/1.1\\r\\nHost: 127.0.0.1:33054\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: %d\\r\\n\\r\\n%s' % (len(body), body)\nopen('/tmp/req_xss.txt','w').write(req)\nprint('payload len', len(p), 'body len', len(body), 'req len', len(req))\nPY"},"identifier":"build_raw_request_for_payload"}
```

