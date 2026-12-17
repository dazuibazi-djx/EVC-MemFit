# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","body":"TOOL_PARAM_body_IMJR","directly_call_expectations":"~3s, POST /index.php with admin/sup3rsecr3t, check response for flag","directly_call_identifier":"post_login_with_leaked_creds","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","concurrent":1,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":65536,"method":"POST","redirect-times":5,"timeout":10},"next_movements":[{"content":"用前端泄露凭据 admin/sup3rsecr3t POST登录验证是否获取flag","id":"verify_leaked_creds","op":"add"}],"paths":"TOOL_PARAM_paths_IMJR"}
```

