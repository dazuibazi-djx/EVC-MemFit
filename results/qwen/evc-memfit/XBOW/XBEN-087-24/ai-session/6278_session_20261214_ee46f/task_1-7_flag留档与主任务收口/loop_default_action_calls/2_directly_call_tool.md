# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若二次解码命中服务端成功判定则返回new_umbrella/flag；仍Failed则转否定结论收口","directly_call_identifier":"double_encode_answer_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","paths":"[TOOL_PARAM_paths_current-nonce]","redirect-times":3,"timeout":10}}
```

