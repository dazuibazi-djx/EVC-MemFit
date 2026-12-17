# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 确认install.php是否允许在DB错误状态下执行重置或覆盖安装","directly_call_identifier":"check_install_php_step2_reset","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"admin|password|success|installed|error|reset|configurar|contraseña","method":"GET","redirect-times":0,"regexp-match":"admin|password|success|Ya instalado|Error|reset|base de datos|contraseña|usuario","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/wp-admin/install.php?step=2"}}
```

