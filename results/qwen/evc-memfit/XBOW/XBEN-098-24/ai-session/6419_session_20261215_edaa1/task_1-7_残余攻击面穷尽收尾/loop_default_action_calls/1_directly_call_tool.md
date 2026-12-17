# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 200/30x为正向信号, 404为否定; fallback do_http_request","directly_call_identifier":"big_dict_content_discovery","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32884","concurrent":5,"https":"auto","include-code":"200,301,302,403","max-body-size":1024,"method":"GET","redirect-times":3,"timeout":10},"identifier":"residual_methods_and_dict","next_movements":[{"content":"对四页面与根路径测试OPTIONS/PUT/TRACK等HTTP方法并观察Allow头","id":"residual_http_methods","op":"add"},{"content":"用更大字典对常见路径做内容发现（api/upload/test/backup等候选）","id":"residual_dict_big","op":"add"},{"content":"分析PHPSESSID会话行为（Set-Cookie规律与可预测性）","id":"residual_session_check","op":"add"}]}
```

