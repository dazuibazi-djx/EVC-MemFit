# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 发送YAML反序列化RCE payload确认执行并尝试获取flag输出

## Params

```json
{"@action":"tool_compose","human_readable_thought":"发送YAML反序列化RCE payload确认执行并尝试获取flag输出","identifier":"test_yaml_rce_payloads","next_movements":[{"id":"yaml_rce_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_os_system\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with YAML !!python/object/apply:os.system payload to confirm RCE execution\",\"depends_on\":[]},{\"call_id\":\"test_write_static\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with YAML payload writing env to static dir for file read\",\"depends_on\":[]},{\"call_id\":\"test_subproc\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with subprocess.check_output payload testing if error leaks output\",\"depends_on\":[]}]"}
```

