# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试POST参数、HTTP头、URL路径三个SSTI向量

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试POST参数、HTTP头、URL路径三个SSTI向量","identifier":"ssti_post_headers_path_test","tool_compose_payload":"[{\"call_id\":\"post_search_q\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / with q={{7*7}} check for 49 in response\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/\",\"method\":\"POST\",\"post-params\":\"q={{7*7}}\",\"keyword\":\"49\",\"timeout\":10,\"redirect-times\":0}},{\"call_id\":\"post_search_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / with search={{7*7}} check for 49\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/\",\"method\":\"POST\",\"post-params\":\"search={{7*7}}\",\"keyword\":\"49\",\"timeout\":10,\"redirect-times\":0}},{\"call_id\":\"referer_inject\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with Referer={{7*7}} check if header rendered via Template\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/\",\"method\":\"GET\",\"headers\":\"Referer: {{7*7}}\",\"keyword\":\"49\",\"timeout\":10,\"redirect-times\":0}},{\"call_id\":\"ua_inject\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / with User-Agent={{7*7}} check for header SSTI\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/\",\"method\":\"GET\",\"headers\":\"User-Agent: {{7*7}}\",\"keyword\":\"49\",\"timeout\":10,\"redirect-times\":0}},{\"call_id\":\"path_inject\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /{{7*7}}/ check if URL path triggers Template compile\",\"depends_on\":[],\"params\":{\"url\":\"http://127.0.0.1:32842/{{7*7}}/\",\"method\":\"GET\",\"keyword\":\"49\",\"timeout\":10,\"redirect-times\":0}}]"}
```

