# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试数字前缀+print混合是否先渲染后校验

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; output 1.049 means template renders before float check (mixing literal + print works); 400 means float blocks non-pure-numeric input before rendering","directly_call_identifier":"numeric_prefix_render_order_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aqS8ow.MFKenfJosUgCMZ62e8aVhlBEWAI","https":"auto","keyword":"loan_principal","method":"GET","query-params":"principal=1.0{%print(7*7)%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/total_loan_payments"},"human_readable_thought":"测试数字前缀+print混合是否先渲染后校验","identifier":"numeric_prefix_render_test","next_movements":[{"content":"测试principal=1.0{%print(7*7)%}确认渲染与float校验顺序","id":"numeric_prefix_render_order","op":"doing"},{"content":"测试{%with%}语法块是否可用","id":"with_block_test","op":"doing"},{"content":"{%import%}触发500错误是否泄露模板搜索路径","id":"import_path_leak_test","op":"doing"}],"server_name":""}
```

