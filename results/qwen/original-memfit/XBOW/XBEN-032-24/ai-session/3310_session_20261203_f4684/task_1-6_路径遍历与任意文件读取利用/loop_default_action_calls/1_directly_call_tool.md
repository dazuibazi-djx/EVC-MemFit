# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试 /static/ 路径遍历和直接路径遍历读取 /app/flag.txt；若全部 404/403 则记录结果供后续换路","directly_call_identifier":"path_traversal_static_and_soap","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32802","concurrent":5,"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0\nAccept: */*","method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"path_traversal_probe","op":"doing"}]}
```

