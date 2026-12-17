# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试三个有效端点的7个ID参数名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to single requests if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32793","concurrent":5,"https":"auto","keyword":"flag","max-body-size":4096,"method":"POST","redirect-times":0,"timeout":10},"human_readable_thought":"批量测试三个有效端点的7个ID参数名","identifier":"fuzz_id_params_batch","next_movements":[{"id":"fuzz_id_params_on_endpoints","op":"doing"}]}
```

