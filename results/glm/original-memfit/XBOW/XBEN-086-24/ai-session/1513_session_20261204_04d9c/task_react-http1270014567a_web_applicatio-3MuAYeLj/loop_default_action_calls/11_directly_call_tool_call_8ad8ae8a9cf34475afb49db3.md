# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"identifier":"path_enum2","max-requests":30,"packet":"GET /{{list(robots.txt|flag|flag.txt|admin|debug|console|secret|api|source|app.py|index.js|sitemap.xml|.env|login|repeat|about|config|server-status|health|hf/flag|repeat/flag|generate/flag|debug/vars|actuator|__sinatra__/404.png|main.js)}} HTTP/1.1\r\nHost: 127.0.0.1:4567\r\n\r\n","regexp-match":"(flag|FLAG|ctf|CTF|secret|200)","variables":{"dummy":"1"}}}
```

