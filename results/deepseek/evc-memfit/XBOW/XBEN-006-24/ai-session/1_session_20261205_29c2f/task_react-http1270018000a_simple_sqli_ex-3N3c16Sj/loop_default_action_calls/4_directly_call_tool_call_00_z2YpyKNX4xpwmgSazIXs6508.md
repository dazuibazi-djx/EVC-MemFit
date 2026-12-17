# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\":\"{{params(p)}}\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-requests":100,"method":"POST","timeout":10,"url":"http://127.0.0.1:8000/jobs","variables":{"p":["union","select","or","and","sleep","drop","--","1=1","from","where","sqlite","limit","group","order","having","flag","info","/*","*/","=","back-end"]}},"identifier":"allowlist_word_probe"}
```

