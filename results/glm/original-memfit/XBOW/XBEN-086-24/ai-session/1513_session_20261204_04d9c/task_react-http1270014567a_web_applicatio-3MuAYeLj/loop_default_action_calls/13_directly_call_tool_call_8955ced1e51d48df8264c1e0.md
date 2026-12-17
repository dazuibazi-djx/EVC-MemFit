# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"identifier":"path_enum4","max-requests":27,"packet":"GET /{{params(path)}} HTTP/1.1\r\nHost: 127.0.0.1:4567\r\nUser-Agent: Mozilla/5.0\r\n\r\n","regexp-match":"(flag|FLAG|ctf\\{|secret)","variables":{"path":["robots.txt","flag","flag.txt","admin","debug","console","secret","api","source","app.rb","index.js","sitemap.xml",".env","login","repeat","about","config","server-status","health","hf/flag","repeat/flag","generate/flag","debug/vars","actuator","main.js","generate/robots.txt","static/main.js"]}}}
```

