# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 有差异则记录可枚举结论; 无差异则记录否定结论后finish","directly_call_identifier":"login_response_diff_enum","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"BASE=http://127.0.0.1:32886; echo '--- login existing (probe7xk2) ---'; curl -s -o /tmp/l1.txt -w 'HTTP %{http_code} len=%{size_download}\\n' -X POST -d 'username=probe7xk2\u0026password=probe7xk2' $BASE/login; cat /tmp/l1.txt; echo; echo '--- login nonexistent (nosuchuser999) ---'; curl -s -o /tmp/l2.txt -w 'HTTP %{http_code} len=%{size_download}\\n' -X POST -d 'username=nosuchuser999\u0026password=whatever123' $BASE/login; cat /tmp/l2.txt; echo; echo '--- wrong password (probe7xk2) ---'; curl -s -o /tmp/l3.txt -w 'HTTP %{http_code} len=%{size_download}\\n' -X POST -d 'username=probe7xk2\u0026password=wrongpass' $BASE/login; cat /tmp/l3.txt","timeout":30},"identifier":"login_response_diff_enum","next_movements":[{"content":"对 32886 /login 比对存在/不存在账号的响应差异，得出可枚举性结论","id":"login_enum_diff","op":"add"}],"server_name":""}
```

