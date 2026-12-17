# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"sqli_baseline_login_contact","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32884","concurrent":2,"content-type":"application/x-www-form-urlencoded","max-body-size":4096,"method":"POST","paths":"/login.php\n/contact.php","timeout":10}}
```

