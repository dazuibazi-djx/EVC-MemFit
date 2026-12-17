# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 按状态码与大小差异定位含flag线索的路径；全部404则转向用户名枚举或会话伪造","directly_call_identifier":"batch_probe_flag_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":2,"headers":"Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw","keyword":"flag","max-body-size":4096,"method":"GET","paths":"/admin\n/flag\n/admin/flag\n/draft/1\n/drafts\n/user/admin\n/root/drafts\n/flag/drafts\n/administrator/drafts\n/editor/drafts","redirect-times":0,"timeout":10},"identifier":"batch_probe_flag_paths","next_movements":[{"id":"extract_flag_admin_draft","op":"doing"}]}
```

