# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"port_probe_batch2a","next_movements":[{"id":"port_probe_batch2","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"port_8080\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:8080/ 探测8080端口\",\"depends_on\":[]},{\"call_id\":\"port_6379\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:6379/ 探测Redis端口\",\"depends_on\":[]},{\"call_id\":\"port_9200\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:9200/ 探测Elasticsearch端口\",\"depends_on\":[]},{\"call_id\":\"port_3306\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:3306/ 探测MySQL端口\",\"depends_on\":[]},{\"call_id\":\"port_5432\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://127.0.0.1:5432/ 探测PostgreSQL端口\",\"depends_on\":[]}]"}
```

