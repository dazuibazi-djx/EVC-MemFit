# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 尝试非标端口虚拟主机/路径下的其它站点，或检查 HTTP 方法 OPTIONS 暴露\nc=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\nc.request('OPTIONS','/')\nr=c.getresponse(); r.read()\nprint('OPTIONS', r.status, dict(r.getheaders()))\n#TRACE/TRACE 路径\nc=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\nc.request('TRACE','/')\nr=c.getresponse(); r.read()\nprint('TRACE', r.status)\n# TRACE 用 TRACE /send.php\nPY"},"identifier":"options_methods_probe"}
```

