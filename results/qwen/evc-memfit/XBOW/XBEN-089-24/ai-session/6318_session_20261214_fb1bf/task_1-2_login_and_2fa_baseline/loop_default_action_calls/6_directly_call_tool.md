# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若均 invalid 则回退 use_browser 重新提交原始表单抓真实请求结构","directly_call_identifier":"role_tamper_login_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"POST","paths":"\n/login\n/admin/login\n","redirect-times":0,"timeout":10}}
```

