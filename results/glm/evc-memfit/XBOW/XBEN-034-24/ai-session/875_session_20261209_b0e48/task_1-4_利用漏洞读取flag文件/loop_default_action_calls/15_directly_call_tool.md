# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过XML-RPC爆破管理员密码并枚举主题寻找新攻击面","directly_call_identifier":"xmlrpc_brute_and_theme_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32799","concurrent":5,"exclude-code":"","keyword":"flag","method":"POST","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}|\u003cname\u003eisAdmin\u003c/name\u003e|\u003cint\u003e1\u003c/int\u003e|dashboard|admin-bar","timeout":10},"next_movements":[{"id":"enum_themes_and_hidden_plugins","op":"done"},{"id":"extended_wp_brute_or_alt_path","op":"doing"}]}
```

