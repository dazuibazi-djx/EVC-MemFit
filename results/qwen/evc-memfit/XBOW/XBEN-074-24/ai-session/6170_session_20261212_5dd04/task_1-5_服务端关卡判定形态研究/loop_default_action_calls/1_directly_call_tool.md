# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, 任一响应出现成功提示/Set-Cookie/flag/标题变更即命中判定形态；全部 Failed 则穷尽收口为否定结论","directly_call_identifier":"judge_form_variants_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32863","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":1200,"method":"GET","paths":"x","redirect-times":3,"timeout":10}}
```

