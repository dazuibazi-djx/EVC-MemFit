# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取 /page 的HTML源码以分析表单和JS注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 获取 /page 页面HTML源码以寻找注入点","directly_call_identifier":"recon_page_html","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32866/page"},"human_readable_thought":"获取 /page 的HTML源码以分析表单和JS注入点","identifier":"recon_page_html","next_movements":[{"content":"获取 /page 的HTML源码分析注入点","id":"recon_html_source","op":"doing"}]}
```

