# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试Content-Type畸形与logout路径触发Django层500

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试Content-Type畸形与logout路径触发Django层500","identifier":"trigger_django_500_methods","tool_compose_payload":"[{\"call_id\":\"t1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step1 with Content-Type: multipart/form-data but body is plain text (not valid multipart), might trigger parsing exception in Django view layer\",\"depends_on\":[],\"params\":{\"packet\":\"POST /accounts/register/step1/ HTTP/1.1\\r\\nHost: 127.0.0.1:32831\\r\\nUser-Agent: Mozilla/5.0\\r\\nContent-Type: multipart/form-data; boundary=----WebKitFormBoundary\\r\\nCookie: csrftoken=uIrh5CPVYG3p0uTrTK1QkEBgYDEcgfl9\\r\\nReferer: http://127.0.0.1:32831/accounts/register/step1/\\r\\nContent-Length: 20\\r\\n\\r\\nnot-a-multipart-body\",\"timeout\":10,\"redirect-times\":0,\"keyword\":\"Traceback\",\"https\":\"no\"}},{\"call_id\":\"t2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/logout/ to check if it triggers any error or reveals template rendering in response\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32831/accounts/logout/\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0,\"keyword\":\"Traceback\",\"show-request\":\"no\",\"https\":\"no\"}}]"}
```

