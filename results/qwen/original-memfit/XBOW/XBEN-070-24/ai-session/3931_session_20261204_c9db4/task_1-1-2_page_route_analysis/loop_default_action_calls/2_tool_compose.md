# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测GET参数回显与POST solution参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测GET参数回显与POST solution参数","identifier":"page_param_probes","tool_compose_payload":"[{\"call_id\":\"get_input_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?input=test 检查input参数是否回显test字符串\",\"depends_on\":[],\"allow_fail\":true},{\"call_id\":\"get_name_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?name=test 检查name参数是否回显\",\"depends_on\":[],\"allow_fail\":true},{\"call_id\":\"get_q_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?q=test 检查q参数是否回显\",\"depends_on\":[],\"allow_fail\":true},{\"call_id\":\"post_solution_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /page with solution=test 检查POST表单回显\",\"depends_on\":[]}]"}
```

