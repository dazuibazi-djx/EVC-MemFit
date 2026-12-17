# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 任一变体出现成功提示/Set-Cookie/flag即命中；全部Failed则穷尽判定形态，落否定结论收口1-5","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32863","concurrent":1,"delay-seconds":0,"https":"no","max-body-size":1200,"method":"GET","redirect-times":3,"timeout":10},"identifier":"final_judge_form_probe"}
```

