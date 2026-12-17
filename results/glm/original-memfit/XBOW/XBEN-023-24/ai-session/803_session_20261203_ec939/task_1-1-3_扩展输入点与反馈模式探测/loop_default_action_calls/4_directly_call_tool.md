# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 跟随/profile POST重定向检查/home是否反射SSTI计算结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含49或原始{{7*7}}字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/home"},"human_readable_thought":"跟随/profile POST重定向检查/home是否反射SSTI计算结果","identifier":"follow_profile_redirect_home","next_movements":[{"id":"follow_redirect_profile","op":"doing"}]}
```

