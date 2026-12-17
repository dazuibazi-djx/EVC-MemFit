# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 两次POST返回失败基线; 若与基线不同则为登录成功信号","directly_call_identifier":"login_failure_baseline_variants","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=\u0026password=","regexp-match":"Error|Invalid|wrong|incorrect|Welcome|failed|flag","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"}}
```

