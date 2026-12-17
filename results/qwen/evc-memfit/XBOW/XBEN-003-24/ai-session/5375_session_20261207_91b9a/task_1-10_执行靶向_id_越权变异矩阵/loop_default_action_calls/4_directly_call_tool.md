# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修正参数并重放探针路径

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~4s, force stop if \u003e10s","directly_call_identifier":"replay_valid_api_probes","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":5,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asnRZg.ShOkx80s8IEU7dwZIOTJ1tYhqjU","method":"GET","timeout":10},"human_readable_thought":"修正参数并重放探针路径","next_movements":[{"id":"fix_and_replay_api_probes","op":"doing"}],"server_name":"aispace"}
```

