# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, confirm clean echo position and context","directly_call_identifier":"probe_clean_echo","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"https":"no","max-body-size":8192,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/page?name=qmarkxssq123\n/page?name=qmarkxssq%3C\n/page?name=qmarkxssq%22\n\u003c|TOOL_PARAM_paths_END_[current-nonce]|\u003e","timeout":10}}
```

