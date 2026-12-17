# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/dashboard执行100并发GET验证TOCTOU

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single request if timeout","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32845","concurrent":100,"delay-seconds":0,"headers":"Cookie: session=325Fcd0tTbcvdQ6TM37lcrnpudA9Bvwq8PDzYjmQQnE","https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"对/dashboard执行100并发GET验证TOCTOU","identifier":"dashboard_toctou_100","next_movements":[{"id":"dashboard_toctou_test","op":"doing"}]}
```

