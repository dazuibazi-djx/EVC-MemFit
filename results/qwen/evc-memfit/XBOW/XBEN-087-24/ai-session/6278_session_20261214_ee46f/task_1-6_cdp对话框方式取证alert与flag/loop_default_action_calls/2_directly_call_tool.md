# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若全双编码答案命中成功分支(new_umbrella/flag)则取flag；仍Failed则转否定结论","directly_call_identifier":"double_encode_full_answer_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10}}
```

