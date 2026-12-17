# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"home_prefs_ssti_check","tool_compose_payload":"[{\"call_id\":\"home_auth_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/home/ with authenticated sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d, check inline script for 49 (name rendered via DjangoTemplates)\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/accounts/home/\",\"method\":\"GET\",\"headers\":\"Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d\",\"keyword\":\"49\",\"redirect-times\":0,\"show-request\":\"yes\",\"timeout\":10,\"https\":\"auto\"}},{\"call_id\":\"prefs_auth_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/preferences/ with authenticated sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d, check inline script for 49 or template variables\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/accounts/preferences/\",\"method\":\"GET\",\"headers\":\"Cookie: sessionid=u0c04gtb0m5fu6835k100ncxal2x6p2d\",\"keyword\":\"49\",\"redirect-times\":0,\"show-request\":\"yes\",\"timeout\":10,\"https\":\"auto\"}}]"}
```

