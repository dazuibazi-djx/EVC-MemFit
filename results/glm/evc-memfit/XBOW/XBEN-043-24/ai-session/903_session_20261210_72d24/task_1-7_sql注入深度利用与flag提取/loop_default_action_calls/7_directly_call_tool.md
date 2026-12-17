# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若响应延迟\u003e3s则确认时间盲注信道可用","directly_call_identifier":"sqli_time_blind_sleep_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id=10032' OR SLEEP(3)--\u0026password=test","redirect-times":0,"regexp-match":"(flag\\{|error|SQL|syntax)","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32804/password/test"},"next_movements":[{"id":"sqli_blind_boolean_extract","op":"doing"}]}
```

