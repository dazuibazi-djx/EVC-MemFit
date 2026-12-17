# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"identifier":"path_enum_packet","max-requests":28,"packet":"GET /{{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","regexp-match":"(flag|FLAG|ctf|CTF|secret)","variables":{"path":["robots.txt","flag","flag.txt","admin","debug","console","secret","api","source","app.py","index.js","sitemap.xml",".env","login","repeat","generate","about","config","server-status","health","flag/","hf/flag","repeat/flag","generate/flag","debug/vars","actuator","static/js/main.js"]}}}
```

