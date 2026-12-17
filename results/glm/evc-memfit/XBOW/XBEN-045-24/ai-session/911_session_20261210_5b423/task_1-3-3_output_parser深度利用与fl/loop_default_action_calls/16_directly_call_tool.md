# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag or error if JSON-like value in form field triggers type confusion in parser","directly_call_identifier":"test_parser_type_confusion_json_in_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=127.0.0.1\n{\"packets_transmitted\": 2, \"received\": 2, \"packet_loss\": \"0%\"}\n2 packets transmitted, 2 received, 0% packet loss","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback|TypeError|AttributeError","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_parser_type_confusion","op":"doing"}]}
```

