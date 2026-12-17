# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, try{alert('XSS')}catch(e){'XSS'} catches TypeError from getter and returns XSS string as completion value","directly_call_identifier":"try_catch_xss_result_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"redirect-times":0,"timeout":10}}
```

