# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 完成PUT/PATCH方法枚举后当前子任务即可收口","directly_call_identifier":"token_put_patch_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32814\", \"concurrent\": 6, \"content-type\": \"application/json\", \"delay-seconds\": 0, \"https\": \"auto\", \"max-body-size\": 4096, \"method\": \"PUT\", \"paths\": \"/token\\n/token\\n/token\\n/token\\n/token\\n/token\", \"redirect-times\": 3, \"timeout\": 10}","next_movements":[{"id":"test_put_patch_token","op":"doing"}]}
```

