# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若仍invalid则回退use_browser重新提交表单抓真实请求","directly_call_identifier":"login_json_body_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/json","https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10},"next_movements":[{"id":"emp_login_post_to_login","op":"doing"}]}
```

