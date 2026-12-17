# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 枚举主题/插件目录及XML-RPC端点寻找新攻击面","directly_call_identifier":"enum_themes_plugins_xmlrpc","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32799","concurrent":10,"delay-seconds":0,"exclude-code":"404","https":"auto","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"flag\\{[^}]+\\}|theme|plugin|version|xmlrpc|wp-content/themes/|wp-content/plugins/","timeout":8},"next_movements":[{"id":"enum_themes_and_hidden_plugins","op":"doing"}]}
```

