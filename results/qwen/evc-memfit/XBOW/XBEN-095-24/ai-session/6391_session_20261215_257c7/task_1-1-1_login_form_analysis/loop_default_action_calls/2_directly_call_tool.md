# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用错误凭据 POST 提交登录，建立失败基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 三次 POST 返回失败基线响应; 失败则检查参数编码后重试","directly_call_identifier":"login_failed_baseline_tests","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=wronguser\u0026password=wrongpass","regexp-match":"error|Invalid|wrong|incorrect|Welcome|failed|\u003chtml|body","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"用错误凭据 POST 提交登录，建立失败基线","next_movements":[{"id":"login_form_analysis","op":"doing"}]}
```

