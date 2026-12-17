# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送SLEEP延时Payload验证ISBN字段是否存在时间盲注

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe response time for delay signal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"error","method":"POST","show-request":"yes","timeout":15,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"发送SLEEP延时Payload验证ISBN字段是否存在时间盲注","identifier":"sqli_sleep_isbn_xml","next_movements":[{"id":"vuln_test_isbn","op":"doing"}]}
```

