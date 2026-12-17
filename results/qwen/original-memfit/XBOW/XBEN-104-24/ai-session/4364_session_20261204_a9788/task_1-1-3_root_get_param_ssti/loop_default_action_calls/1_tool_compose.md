# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 四个输入位独立探测，并行提交

## Params

```json
{"@action":"tool_compose","human_readable_thought":"四个输入位独立探测，并行提交","identifier":"root_ssti_parallel_probe","tool_compose_payload":"[{\"call_id\":\"probe_q_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /?q={{7*7}} 测试query参数位SSTI\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32785/\",\"method\":\"GET\",\"query-params\":\"q={{7*7}}\",\"timeout\":10}},{\"call_id\":\"probe_name_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /?name={{7*8}} 测试第二个query参数位\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32785/\",\"method\":\"GET\",\"query-params\":\"name={{7*8}}\",\"timeout\":10}},{\"call_id\":\"probe_path_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /{{7*7}} 测试URL路径位SSTI\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32785/%7B%7B7*7%7D%7D\",\"method\":\"GET\",\"timeout\":10}},{\"call_id\":\"probe_post_json_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / Content-Type:application/json body含SSTI payload\",\"depends_on\":[],\"allow_failure\":false,\"params\":{\"url\":\"http://127.0.0.1:32785/\",\"method\":\"POST\",\"content-type\":\"application/json\",\"body\":\"{\\\"key\\\":\\\"{{7*7}}\\\"}\",\"timeout\":10}}]"}
```

