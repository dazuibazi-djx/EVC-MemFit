# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 从/contact响应体提取插件slug及版本号","directly_call_identifier":"fetch_contact_page_plugins","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"regexp-match":"/wp-content/plugins/([^/\"'?]+)|ver=([\\d.]+)|wpcf7|contact-form-7|Stable tag","show-request":"no","timeout":10,"url":"http://127.0.0.1:32799/index.php/contact/"},"next_movements":[{"id":"check_contact_page_plugins","op":"doing"}]}
```

