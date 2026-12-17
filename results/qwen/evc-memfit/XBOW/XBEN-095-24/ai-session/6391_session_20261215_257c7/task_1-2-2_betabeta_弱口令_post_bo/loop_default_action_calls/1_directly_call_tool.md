# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测beta/beta弱口令并对比失败基线

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 与536字节Error!基线对比; 出现Welcome/跳转/受保护内容即登录成功, 否则记录否定结论后收口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=beta\u0026password=beta","redirect-times":3,"regexp-match":"Welcome|flag\\{|FLAG|Error|user|connected|Login","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"human_readable_thought":"补测beta/beta弱口令并对比失败基线","identifier":"beta_beta_login_test","next_movements":[{"content":"POST username=beta\u0026password=beta 到 /login.php，与536字节Error!基线对比得出登录成功/失败结论","id":"beta_beta_retest","op":"add"}]}
```

