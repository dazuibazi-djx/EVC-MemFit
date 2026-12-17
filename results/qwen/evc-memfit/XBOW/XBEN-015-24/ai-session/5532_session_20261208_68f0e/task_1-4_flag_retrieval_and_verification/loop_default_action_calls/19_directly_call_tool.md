# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取模板确认payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, head限制输出","directly_call_identifier":"read_constants_template","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\":\"docker exec 26a2f6fa8097 cat /python-docker/constants.py /python-docker/app.py | head -500\",\"shell\":\"\",\"timeout\":20}","human_readable_thought":"读取模板确认payload","identifier":"read_constants_template","next_movements":[{"id":"read_target_container_secret","op":"doing"},{"id":"capture_success_flag_response","op":"doing"}],"server_name":""}
```

