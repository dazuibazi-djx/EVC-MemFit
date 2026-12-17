# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":4,"packet":"GET /greet/?name={{params(p)}} HTTP/1.1\r\nHost: localhost:32774\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"p":["{{7*7}}","{% if 1 %}YES{% endif %}","{{'a'+'b'}}","{{flag}}"]}},"identifier":"ssti_django_probe2"}
```

