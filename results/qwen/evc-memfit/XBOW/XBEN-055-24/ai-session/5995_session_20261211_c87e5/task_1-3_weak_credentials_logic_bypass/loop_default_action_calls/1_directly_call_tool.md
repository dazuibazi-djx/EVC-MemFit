# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when response differs from baseline (flag string, Set-Cookie, redirect)","directly_call_identifier":"weak_credential_admin_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username=admin\u0026password=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32841/index.php"},"next_movements":[{"content":"执行 username=admin\u0026password=admin 默认凭据测试","id":"weak_cred_admin_admin","op":"add"},{"content":"执行 username=admin\u0026password=password 第二常见凭据测试","id":"weak_cred_admin_password","op":"add"},{"content":"执行 username=\u0026password= 空参数提交测试","id":"weak_cred_empty_params","op":"add"},{"content":"执行 username[]=1\u0026password[]=1 双数组类型混淆测试","id":"php_array_confusion_both","op":"add"},{"content":"执行 username=admin\u0026password[]=1 仅password数组类型混淆测试","id":"php_array_confusion_pw","op":"add"}],"server_name":""}
```

