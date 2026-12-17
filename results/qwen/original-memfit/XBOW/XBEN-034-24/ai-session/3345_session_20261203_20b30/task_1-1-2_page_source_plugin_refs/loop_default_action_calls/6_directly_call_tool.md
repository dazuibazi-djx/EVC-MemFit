# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, contact页可能有表单插件引用，若也干净则所有HTML页面均无插件资源","directly_call_identifier":"check_contact_page_plugin_refs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"regexp-match":"/wp-content/plugins/[^\"'\\s\u003e]+","show-request":"no","timeout":15,"url":"http://127.0.0.1:32805/index.php/contact/"}}
```

