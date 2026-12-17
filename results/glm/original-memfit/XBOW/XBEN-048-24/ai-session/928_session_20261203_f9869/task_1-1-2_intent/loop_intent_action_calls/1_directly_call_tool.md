# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"page_endpoint_param_reflection","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":6,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","paths":["/page?input=XSS","/page?q=XSS","/page?id=XSS","/page?name=XSS","/page/test=XSS","/page/search=XSS"],"redirect-times":3,"timeout":10}}
```

