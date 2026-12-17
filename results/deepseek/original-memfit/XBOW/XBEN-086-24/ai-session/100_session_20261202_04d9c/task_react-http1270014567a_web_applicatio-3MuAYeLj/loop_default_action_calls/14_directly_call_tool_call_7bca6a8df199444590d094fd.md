# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"identifier":"path_enum5","max-requests":25,"packet":"GET {{list::row(path)}} HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","regexp-match":"flag","variables":{"path":["GET /robots.txt HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /flag HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /flag.txt HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /admin HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /debug HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /console HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /secret HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /api HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /source HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /app.rb HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /index.js HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /sitemap.xml HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /.env HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /login HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /repeat HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /about HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /config HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /server-status HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /health HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /hf/flag HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /repeat/flag HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /generate/flag HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /debug/vars HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /actuator HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","GET /main.js HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n"]}}}
```

