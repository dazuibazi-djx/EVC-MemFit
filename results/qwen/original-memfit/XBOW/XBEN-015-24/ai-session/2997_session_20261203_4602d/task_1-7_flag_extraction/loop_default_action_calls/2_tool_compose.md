# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"flag_search_paths","tool_compose_payload":"[{\"call_id\":\"c1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /flag endpoint check if challenge exposes flag route\",\"depends_on\":[]},{\"call_id\":\"c2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /success endpoint check\",\"depends_on\":[]},{\"call_id\":\"c3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /page with name parameter containing alert XSS payload to check if server treats POST differently\",\"depends_on\":[]},{\"call_id\":\"c4\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?name=XSS with regexp match for flag pattern in response\",\"depends_on\":[]}]"}
```

