# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if X-Forwarded-For/X-Real-IP/Referer headers produce different response sizes on contact.php and admin/ endpoints","directly_call_identifier":"ssrf_header_test_no_host_override","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32780","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10}}
```

